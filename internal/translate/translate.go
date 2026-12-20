package translate

import (
	"context"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/speedware/speedware-tech/internal/content"
	"github.com/speedware/speedware-tech/internal/store"
	"github.com/speedware/speedware-tech/locales"
)

const (
	maxRequestRunes = 2500
	retryDelay      = time.Minute
	formatText      = "text"
	formatHTML      = "html"
)

type Service struct {
	store  *store.Store
	client *client
	wake   chan struct{}
	mu     sync.Mutex
	failed string
}

type Status struct {
	Enabled bool   `json:"enabled"`
	Ready   int    `json:"ready"`
	Total   int    `json:"total"`
	Error   string `json:"error"`
}

func New(st *store.Store, url string) *Service {
	service := &Service{store: st, wake: make(chan struct{}, 1)}
	if url != "" {
		service.client = &client{url: url, http: http.Client{Timeout: requestTimeout}}
	}
	return service
}

func (s *Service) Enabled() bool { return s.client != nil }

func (s *Service) Wake() {
	select {
	case s.wake <- struct{}{}:
	default:
	}
}

func (s *Service) Run(ctx context.Context) {
	if !s.Enabled() {
		return
	}
	for {
		var retry <-chan time.Time
		err := s.sync(ctx)
		if ctx.Err() != nil {
			return
		}
		if err != nil {
			slog.Error("translate", "error", err)
			retry = time.After(retryDelay)
		}
		s.setError(err)
		select {
		case <-ctx.Done():
			return
		case <-s.wake:
		case <-retry:
		}
	}
}

func (s *Service) setError(err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.failed = ""
	if err != nil {
		s.failed = err.Error()
	}
}

func (s *Service) Status(ctx context.Context) (Status, error) {
	s.mu.Lock()
	status := Status{Enabled: s.Enabled(), Error: s.failed}
	s.mu.Unlock()
	sources, err := s.sources(ctx)
	if err != nil {
		return status, err
	}
	for _, lang := range targets() {
		done, err := s.store.Translations(ctx, lang, sources)
		if err != nil {
			return status, err
		}
		status.Ready += len(done)
		status.Total += len(sources)
	}
	return status, nil
}

func targets() []string { return locales.Langs[1:] }

func isHTML(text string) bool { return strings.HasPrefix(text, "<") }

func needed(text string) bool {
	if isHTML(text) {
		return content.Translatable(text)
	}
	return content.HasRussian(text)
}

func (s *Service) sources(ctx context.Context) ([]string, error) {
	banner, err := s.store.Banner(ctx)
	if err != nil {
		return nil, err
	}
	texts := []string{banner.Text, banner.LinkText}
	software, err := s.store.Software(ctx, true)
	if err != nil {
		return nil, err
	}
	for _, item := range software {
		texts = append(texts, item.Description)
	}
	categories, err := s.store.Categories(ctx)
	if err != nil {
		return nil, err
	}
	for _, category := range categories {
		texts = append(texts, category.Name, category.Text)
	}
	posts, err := s.store.Posts(ctx, true)
	if err != nil {
		return nil, err
	}
	for _, post := range posts {
		blocks, err := content.Blocks(post.Body)
		if err != nil {
			return nil, err
		}
		texts = append(append(texts, post.Title, post.Excerpt), blocks...)
	}
	seen := map[string]bool{}
	result := []string{}
	for _, text := range texts {
		if !seen[text] && needed(text) {
			seen[text] = true
			result = append(result, text)
		}
	}
	return result, nil
}

func (s *Service) sync(ctx context.Context) error {
	sources, err := s.sources(ctx)
	if err != nil {
		return err
	}
	for _, lang := range targets() {
		done, err := s.store.Translations(ctx, lang, sources)
		if err != nil {
			return err
		}
		var plain, html []string
		for _, text := range sources {
			if _, ok := done[text]; ok {
				continue
			}
			if isHTML(text) {
				html = append(html, text)
			} else {
				plain = append(plain, text)
			}
		}
		if err := s.translateAll(ctx, lang, formatText, plain); err != nil {
			return err
		}
		if err := s.translateAll(ctx, lang, formatHTML, html); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) translateAll(ctx context.Context, lang, format string, texts []string) error {
	for len(texts) > 0 {
		originals, request := []string{}, []string{}
		size := 0
		for _, text := range texts {
			prepared := text
			if format == formatHTML {
				prepared = content.MarkCode(text)
			}
			length := utf8.RuneCountInString(prepared)
			if len(request) > 0 && size+length > maxRequestRunes {
				break
			}
			originals, request = append(originals, text), append(request, prepared)
			size += length
		}
		texts = texts[len(originals):]
		translated, err := s.client.translate(ctx, lang, format, request)
		if err != nil {
			return err
		}
		result := make(map[string]string, len(originals))
		for i, original := range originals {
			result[original] = original
			if format == formatText {
				if text := strings.TrimSpace(translated[i]); text != "" {
					result[original] = text
				}
			} else if restored, ok := content.RestoreCode(original, translated[i]); ok {
				result[original] = restored
			}
		}
		if err := s.store.SaveTranslations(ctx, lang, result); err != nil {
			return err
		}
	}
	return nil
}

type Texts map[string]string

func (s *Service) Lookup(ctx context.Context, lang string, texts []string) (Texts, error) {
	if lang == locales.Default {
		return nil, nil
	}
	return s.store.Translations(ctx, lang, texts)
}

func (t Texts) Get(text string) string {
	if translated, ok := t[text]; ok {
		return translated
	}
	return text
}

func (t Texts) Covers(texts ...string) bool {
	if len(t) == 0 {
		return false
	}
	for _, text := range texts {
		if _, ok := t[text]; !ok && needed(text) {
			return false
		}
	}
	return true
}
