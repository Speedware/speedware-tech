package web

import (
	"context"
	"errors"
	"mime"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/speedware/speedware-tech/internal/content"
	"github.com/speedware/speedware-tech/internal/store"
	"github.com/speedware/speedware-tech/internal/translate"
	"github.com/speedware/speedware-tech/locales"
)

type bannerView struct {
	Text     string `json:"text"`
	Color    string `json:"color"`
	LinkText string `json:"linkText"`
	LinkURL  string `json:"linkUrl"`
}

type postView struct {
	Slug        string            `json:"slug"`
	Title       string            `json:"title"`
	Excerpt     string            `json:"excerpt"`
	Cover       string            `json:"cover"`
	Translated  bool              `json:"translated,omitempty"`
	Minutes     int               `json:"minutes"`
	PublishedAt *time.Time        `json:"publishedAt"`
	UpdatedAt   time.Time         `json:"-"`
	ID          int               `json:"id,omitempty"`
	HTML        string            `json:"html,omitempty"`
	TOC         []content.Heading `json:"toc,omitempty"`
}

type softwareView struct {
	ID          int    `json:"id"`
	Category    string `json:"category"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Version     string `json:"version"`
	Platform    string `json:"platform"`
	URL         string `json:"url"`
	FileSize    int64  `json:"fileSize"`
}

type categoryView struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Text string `json:"text"`
	Icon string `json:"icon"`
}

type siteView struct {
	Banner     *bannerView    `json:"banner"`
	Categories []categoryView `json:"categories"`
	Software   []softwareView `json:"software"`
}

func requestLang(r *http.Request) string {
	if lang := r.URL.Query().Get("lang"); locales.Valid(lang) {
		return lang
	}
	return locales.Default
}

func pathID(r *http.Request) (int, error) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 32)
	if err != nil || id < 1 {
		return 0, store.ErrNotFound
	}
	return int(id), nil
}

func viewPost(post store.Post, texts translate.Texts) postView {
	view := postView{
		Slug: post.Slug, Title: post.Title, Excerpt: post.Excerpt, Cover: post.Cover,
		Minutes: content.ReadingMinutes(post.Body), PublishedAt: post.PublishedAt, UpdatedAt: post.UpdatedAt,
	}
	if texts.Covers(post.Title, post.Excerpt) {
		view.Title, view.Excerpt, view.Translated = texts.Get(post.Title), texts.Get(post.Excerpt), true
	}
	return view
}

func (s *Server) viewPosts(ctx context.Context, lang string, posts []store.Post) ([]postView, error) {
	sources := make([]string, 0, len(posts)*2)
	for _, post := range posts {
		sources = append(sources, post.Title, post.Excerpt)
	}
	texts, err := s.translator.Lookup(ctx, lang, sources)
	if err != nil {
		return nil, err
	}
	views := make([]postView, 0, len(posts))
	for _, post := range posts {
		views = append(views, viewPost(post, texts))
	}
	return views, nil
}

func (s *Server) siteData(ctx context.Context, lang string) (siteView, error) {
	view := siteView{Categories: []categoryView{}, Software: []softwareView{}}
	banner, err := s.store.Banner(ctx)
	if err != nil {
		return view, err
	}
	software, err := s.store.Software(ctx, true)
	if err != nil {
		return view, err
	}
	categories, err := s.store.Categories(ctx)
	if err != nil {
		return view, err
	}
	sources := []string{banner.Text, banner.LinkText}
	for _, category := range categories {
		sources = append(sources, category.Name, category.Text)
	}
	for _, item := range software {
		sources = append(sources, item.Description)
	}
	texts, err := s.translator.Lookup(ctx, lang, sources)
	if err != nil {
		return view, err
	}
	if banner.Enabled && banner.Text != "" {
		view.Banner = &bannerView{Text: texts.Get(banner.Text), Color: banner.Color, LinkText: texts.Get(banner.LinkText), LinkURL: banner.LinkURL}
	}
	for _, category := range categories {
		view.Categories = append(view.Categories, categoryView{
			ID: category.Slug, Name: texts.Get(category.Name), Text: texts.Get(category.Text), Icon: category.Icon,
		})
	}
	for _, item := range software {
		view.Software = append(view.Software, softwareView{
			ID: item.ID, Category: item.Category, Name: item.Name, Description: texts.Get(item.Description),
			Version: item.Version, Platform: item.Platform, URL: item.URL, FileSize: item.FileSize,
		})
	}
	return view, nil
}

func (s *Server) getSite(w http.ResponseWriter, r *http.Request) error {
	view, err := s.siteData(r.Context(), requestLang(r))
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, view)
}

func (s *Server) publishedPosts(ctx context.Context, lang string) ([]postView, error) {
	posts, err := s.store.Posts(ctx, true)
	if err != nil {
		return nil, err
	}
	return s.viewPosts(ctx, lang, posts)
}

func (s *Server) getPosts(w http.ResponseWriter, r *http.Request) error {
	views, err := s.publishedPosts(r.Context(), requestLang(r))
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, views)
}

func (s *Server) visiblePost(r *http.Request, slug string) (store.Post, bool, error) {
	post, err := s.store.PostBySlug(r.Context(), slug)
	if err != nil {
		return post, false, err
	}
	admin, err := s.auth.Current(r.Context(), sessionToken(r))
	if err != nil {
		return post, false, err
	}
	if !post.Published && admin == nil {
		return post, false, store.ErrNotFound
	}
	return post, admin != nil, nil
}

func (s *Server) fullPost(ctx context.Context, lang string, post store.Post, isAdmin bool) (postView, error) {
	blocks, err := content.Blocks(post.Body)
	if err != nil {
		return postView{}, err
	}
	sources := append([]string{post.Title, post.Excerpt}, blocks...)
	texts, err := s.translator.Lookup(ctx, lang, sources)
	if err != nil {
		return postView{}, err
	}
	if !texts.Covers(sources...) {
		texts = nil
	}
	view := viewPost(post, texts)
	for i, block := range blocks {
		blocks[i] = texts.Get(block)
	}
	if view.HTML, view.TOC, err = content.Assemble(blocks); err != nil {
		return view, err
	}
	if !post.Published {
		view.PublishedAt = nil
	}
	if isAdmin {
		view.ID = post.ID
	}
	return view, nil
}

func (s *Server) getPost(w http.ResponseWriter, r *http.Request) error {
	post, isAdmin, err := s.visiblePost(r, r.PathValue("slug"))
	if err != nil {
		return err
	}
	view, err := s.fullPost(r.Context(), requestLang(r), post, isAdmin)
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, view)
}

func (s *Server) download(w http.ResponseWriter, r *http.Request) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	item, err := s.store.SoftwareByID(r.Context(), id)
	if err != nil {
		return err
	}
	if !item.Published || item.FileKey == "" {
		return store.ErrNotFound
	}
	file, err := s.files.Open(item.FileKey)
	if err != nil {
		return err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return err
	}
	if rng := r.Header.Get("Range"); r.Method == http.MethodGet && (rng == "" || strings.HasPrefix(rng, "bytes=0-")) {
		if err := s.store.CountDownload(r.Context(), id); err != nil {
			return err
		}
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": item.FileName}))
	http.ServeContent(w, r, "", info.ModTime(), file)
	return nil
}

func (s *Server) uploads() http.Handler {
	images := http.StripPrefix("/uploads/", http.FileServer(http.Dir(s.files.ImagesDir())))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		images.ServeHTTP(w, r)
	})
}

func (s *Server) page(w http.ResponseWriter, r *http.Request) error {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		return fail(http.StatusMethodNotAllowed, "Метод не поддерживается")
	}
	if s.pages.serveAsset(w, r) {
		return nil
	}
	route := matchRoute(r.URL.Path)
	if route.redirect != "" {
		http.Redirect(w, r, route.redirect, http.StatusMovedPermanently)
		return nil
	}
	view := pageView{route: route, status: http.StatusOK}
	if route.admin {
		w.Header().Set("X-Robots-Tag", "noindex")
		return s.pages.render(w, view)
	}
	site, err := s.siteData(r.Context(), route.lang)
	if err != nil {
		return err
	}
	view.site = site
	view.boot = map[string]any{"lang": route.lang, "site": site}
	if route.name == routeBlog {
		if view.posts, err = s.publishedPosts(r.Context(), route.lang); err != nil {
			return err
		}
		view.boot["posts"] = view.posts
	}
	if route.slug != "" {
		post, isAdmin, err := s.visiblePost(r, route.slug)
		switch {
		case errors.Is(err, store.ErrNotFound):
			view.route.name = routeNotFound
		case err != nil:
			return err
		default:
			full, err := s.fullPost(r.Context(), route.lang, post, isAdmin)
			if err != nil {
				return err
			}
			view.boot["post"] = full
			view.post = &full
		}
	}
	if view.route.name == routeNotFound {
		view.status = http.StatusNotFound
	}
	return s.pages.render(w, view)
}
