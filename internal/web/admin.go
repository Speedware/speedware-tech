package web

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/speedware/speedware-tech/internal/auth"
	"github.com/speedware/speedware-tech/internal/content"
	"github.com/speedware/speedware-tech/internal/files"
	"github.com/speedware/speedware-tech/internal/store"
)

const (
	uploadTimeout   = 2 * time.Hour
	maxFieldBytes   = 16 << 10
	minPassword     = 10
	maxPassword     = 200
	unprocessable   = http.StatusUnprocessableEntity
	maxShortText    = 200
	maxLongText     = 1000
	badUploadNotice = "Не удалось загрузить файл"
)

var (
	iconPattern  = regexp.MustCompile(`^[a-z]{1,20}$`)
	colorPattern = regexp.MustCompile(`^#[0-9a-f]{6}$`)
	coverPattern = regexp.MustCompile(`^/(uploads/[0-9a-f]{32}\.(png|jpg|webp|gif)|image/blog/[a-z0-9-]+\.jpg)$`)
)

func trim(value string, limit int) string {
	runes := []rune(strings.TrimSpace(value))
	return strings.TrimSpace(string(runes[:min(limit, len(runes))]))
}

func isHTTPURL(value string) bool {
	parsed, err := url.Parse(value)
	return err == nil && (parsed.Scheme == "http" || parsed.Scheme == "https") && parsed.Host != ""
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) error {
	var body struct{ Login, Password string }
	if err := readJSON(w, r, &body); err != nil {
		return err
	}
	if len(body.Password) > maxPassword*4 {
		return fail(http.StatusUnauthorized, "Неверный логин или пароль")
	}
	token, err := s.auth.Login(r.Context(), s.clientIP(r), strings.TrimSpace(body.Login), body.Password)
	switch {
	case errors.Is(err, auth.ErrBlocked):
		return fail(http.StatusTooManyRequests, "Слишком много попыток. Повторите через 15 минут.")
	case errors.Is(err, auth.ErrInvalid):
		return fail(http.StatusUnauthorized, "Неверный логин или пароль")
	case err != nil:
		return err
	}
	s.setSession(w, r, token, auth.SessionTTL)
	return writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) me(w http.ResponseWriter, r *http.Request) error {
	unread, err := s.store.UnreadMessages(r.Context())
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, map[string]any{"login": currentAdmin(r).Login, "maxUploadMb": s.cfg.MaxUploadMB, "translation": s.translator.Enabled(), "unread": unread})
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) error {
	if err := s.auth.Logout(r.Context(), sessionToken(r)); err != nil {
		return err
	}
	s.setSession(w, r, "", 0)
	return writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) changePassword(w http.ResponseWriter, r *http.Request) error {
	var body struct{ Current, Password string }
	if err := readJSON(w, r, &body); err != nil {
		return err
	}
	admin := currentAdmin(r)
	length := len([]rune(body.Password))
	switch {
	case len(body.Current) > maxPassword*4 || !s.auth.Verify(body.Current, admin.PasswordHash):
		return fail(unprocessable, "Текущий пароль неверный")
	case length < minPassword:
		return fail(unprocessable, fmt.Sprintf("Новый пароль должен быть не короче %d символов", minPassword))
	case length > maxPassword:
		return fail(unprocessable, "Новый пароль слишком длинный")
	}
	token, err := s.auth.ChangePassword(r.Context(), admin.ID, body.Password)
	if err != nil {
		return err
	}
	s.setSession(w, r, token, auth.SessionTTL)
	return writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) adminPosts(w http.ResponseWriter, r *http.Request) error {
	posts, err := s.store.Posts(r.Context(), false)
	if err != nil {
		return err
	}
	type row struct {
		ID          int        `json:"id"`
		Slug        string     `json:"slug"`
		Title       string     `json:"title"`
		Cover       string     `json:"cover"`
		Published   bool       `json:"published"`
		PublishedAt *time.Time `json:"publishedAt"`
	}
	rows := make([]row, 0, len(posts))
	for _, post := range posts {
		rows = append(rows, row{ID: post.ID, Slug: post.Slug, Title: post.Title, Cover: post.Cover, Published: post.Published, PublishedAt: post.PublishedAt})
	}
	return writeJSON(w, http.StatusOK, rows)
}

func (s *Server) adminPost(w http.ResponseWriter, r *http.Request) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	post, err := s.store.PostByID(r.Context(), id)
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, post)
}

func (s *Server) savePost(w http.ResponseWriter, r *http.Request) error {
	var post store.Post
	if err := readJSON(w, r, &post); err != nil {
		return err
	}
	post.ID = 0
	if r.PathValue("id") != "" {
		id, err := pathID(r)
		if err != nil {
			return err
		}
		post.ID = id
	}
	post.Title = trim(post.Title, maxShortText)
	post.Excerpt = trim(post.Excerpt, maxLongText)
	post.Body = strings.TrimSpace(post.Body)
	if post.Title == "" {
		return fail(unprocessable, "Укажите заголовок")
	}
	if post.Cover != "" && !coverPattern.MatchString(post.Cover) {
		return fail(unprocessable, "Загрузите обложку заново")
	}
	if post.Slug = content.Slugify(post.Slug); post.Slug == "" {
		post.Slug = content.Slugify(post.Title)
	}
	if post.Slug == "" {
		return fail(unprocessable, "Укажите адрес статьи латиницей")
	}
	saved, err := s.store.SavePost(r.Context(), post)
	if errors.Is(err, store.ErrConflict) {
		return fail(unprocessable, "Статья с таким адресом уже есть")
	}
	if err != nil {
		return err
	}
	s.translator.Wake()
	return writeJSON(w, http.StatusOK, saved)
}

func (s *Server) deletePost(w http.ResponseWriter, r *http.Request) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	if err := s.store.DeletePost(r.Context(), id); err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) preview(w http.ResponseWriter, r *http.Request) error {
	var body struct{ Body string }
	if err := readJSON(w, r, &body); err != nil {
		return err
	}
	html, _, err := content.Render(body.Body)
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, map[string]string{"html": html})
}

func allowLongUpload(w http.ResponseWriter) error {
	return http.NewResponseController(w).SetReadDeadline(time.Now().Add(uploadTimeout))
}

func (s *Server) uploadImage(w http.ResponseWriter, r *http.Request) error {
	if err := allowLongUpload(w); err != nil {
		return err
	}
	reader, err := r.MultipartReader()
	if err != nil {
		return fail(http.StatusBadRequest, badUploadNotice)
	}
	part, err := reader.NextPart()
	if err != nil {
		return fail(http.StatusBadRequest, badUploadNotice)
	}
	name, err := s.files.SaveImage(part)
	switch {
	case errors.Is(err, files.ErrBadImage):
		return fail(unprocessable, "Подходят PNG, JPEG, WebP и GIF")
	case errors.Is(err, files.ErrTooLarge):
		return fail(unprocessable, "Картинка должна быть не больше 15 МБ")
	case err != nil:
		return err
	}
	return writeJSON(w, http.StatusOK, map[string]string{"url": "/uploads/" + name})
}

func (s *Server) adminSoftware(w http.ResponseWriter, r *http.Request) error {
	items, err := s.store.Software(r.Context(), false)
	if err != nil {
		return err
	}
	if items == nil {
		items = []store.Software{}
	}
	return writeJSON(w, http.StatusOK, items)
}

func (s *Server) adminSoftwareItem(w http.ResponseWriter, r *http.Request) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	item, err := s.store.SoftwareByID(r.Context(), id)
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, item)
}

type uploadedFile struct {
	key  string
	name string
	size int64
}

func (s *Server) readSoftwareForm(r *http.Request) (map[string]string, uploadedFile, error) {
	fields := map[string]string{}
	var file uploadedFile
	reader, err := r.MultipartReader()
	if err != nil {
		return fields, file, fail(http.StatusBadRequest, badUploadNotice)
	}
	for {
		part, err := reader.NextPart()
		if errors.Is(err, io.EOF) {
			return fields, file, nil
		}
		if err != nil {
			return fields, file, fail(http.StatusBadRequest, badUploadNotice)
		}
		if part.FormName() != "file" {
			value, err := io.ReadAll(io.LimitReader(part, maxFieldBytes))
			if err != nil {
				return fields, file, fail(http.StatusBadRequest, badUploadNotice)
			}
			fields[part.FormName()] = string(value)
			continue
		}
		if part.FileName() == "" || file.key != "" {
			continue
		}
		if file, err = s.saveFilePart(part); err != nil {
			return fields, file, err
		}
	}
}

func (s *Server) saveFilePart(part *multipart.Part) (uploadedFile, error) {
	key, size, err := s.files.Save(part, s.cfg.MaxUploadMB<<20)
	if errors.Is(err, files.ErrTooLarge) {
		return uploadedFile{}, fail(unprocessable, fmt.Sprintf("Файл больше %d МБ", s.cfg.MaxUploadMB))
	}
	if err != nil {
		return uploadedFile{}, err
	}
	return uploadedFile{key: key, name: part.FileName(), size: size}, nil
}

func (s *Server) saveSoftware(w http.ResponseWriter, r *http.Request) (err error) {
	if err := allowLongUpload(w); err != nil {
		return err
	}
	var current store.Software
	if r.PathValue("id") != "" {
		id, err := pathID(r)
		if err != nil {
			return err
		}
		if current, err = s.store.SoftwareByID(r.Context(), id); err != nil {
			return err
		}
	}
	fields, file, err := s.readSoftwareForm(r)
	defer func() {
		if err != nil {
			s.removeFile(file.key)
		}
	}()
	if err != nil {
		return err
	}

	item := store.Software{
		ID:          current.ID,
		Category:    fields["category"],
		Name:        trim(fields["name"], maxShortText),
		Description: trim(fields["description"], maxLongText),
		Version:     trim(fields["version"], maxShortText),
		Platform:    trim(fields["platform"], maxShortText),
		URL:         trim(fields["url"], maxLongText),
		Published:   fields["published"] == "true",
	}
	if file.key != "" {
		item.FileKey, item.FileName, item.FileSize = file.key, file.name, file.size
	} else if fields["remove_file"] != "true" {
		item.FileKey, item.FileName, item.FileSize = current.FileKey, current.FileName, current.FileSize
	}
	known, err := s.knownCategory(r.Context(), item.Category)
	if err != nil {
		return err
	}
	switch {
	case item.Name == "":
		return fail(unprocessable, "Укажите название")
	case !known:
		return fail(unprocessable, "Выберите категорию")
	case item.URL != "" && !isHTTPURL(item.URL):
		return fail(unprocessable, "Ссылка должна начинаться с https:// или http://")
	case item.FileKey == "" && item.URL == "":
		return fail(unprocessable, "Загрузите файл или укажите ссылку")
	}
	saved, err := s.store.SaveSoftware(r.Context(), item)
	if err != nil {
		return err
	}
	if current.FileKey != saved.FileKey {
		s.removeFile(current.FileKey)
	}
	s.translator.Wake()
	return writeJSON(w, http.StatusOK, saved)
}

func (s *Server) removeFile(key string) {
	if err := s.files.Remove(key); err != nil {
		slog.Error("remove file", "key", key, "error", err)
	}
}

func (s *Server) deleteSoftware(w http.ResponseWriter, r *http.Request) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	item, err := s.store.DeleteSoftware(r.Context(), id)
	if err != nil {
		return err
	}
	s.removeFile(item.FileKey)
	return writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) knownCategory(ctx context.Context, slug string) (bool, error) {
	categories, err := s.store.Categories(ctx)
	return slices.ContainsFunc(categories, func(category store.Category) bool { return category.Slug == slug }) || slug == isoCategory, err
}

func (s *Server) adminCategories(w http.ResponseWriter, r *http.Request) error {
	categories, err := s.store.Categories(r.Context())
	if err != nil {
		return err
	}
	if categories == nil {
		categories = []store.Category{}
	}
	return writeJSON(w, http.StatusOK, categories)
}

func (s *Server) saveCategory(w http.ResponseWriter, r *http.Request) error {
	var category store.Category
	if err := readJSON(w, r, &category); err != nil {
		return err
	}
	category.ID = 0
	if r.PathValue("id") != "" {
		id, err := pathID(r)
		if err != nil {
			return err
		}
		category.ID = id
	}
	category.Name = trim(category.Name, maxShortText)
	category.Text = trim(category.Text, maxShortText)
	base := content.Slugify(category.Name)
	switch {
	case base == "":
		return fail(unprocessable, "Укажите название категории")
	case !iconPattern.MatchString(category.Icon):
		return fail(unprocessable, "Выберите значок")
	}
	category.Slug = base
	for number := 2; ; number++ {
		known, err := s.knownCategory(r.Context(), category.Slug)
		if err != nil {
			return err
		}
		if !known {
			break
		}
		category.Slug = fmt.Sprintf("%s-%d", base, number)
	}
	saved, err := s.store.SaveCategory(r.Context(), category)
	if errors.Is(err, store.ErrConflict) {
		return fail(unprocessable, "Такая категория уже есть")
	}
	if err != nil {
		return err
	}
	s.translator.Wake()
	return writeJSON(w, http.StatusOK, saved)
}

func (s *Server) deleteCategory(w http.ResponseWriter, r *http.Request) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	err = s.store.DeleteCategory(r.Context(), id)
	if errors.Is(err, store.ErrConflict) {
		return fail(unprocessable, "В категории есть программы. Сначала перенесите их в другую или удалите.")
	}
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) adminBanner(w http.ResponseWriter, r *http.Request) error {
	banner, err := s.store.Banner(r.Context())
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, banner)
}

func (s *Server) saveBanner(w http.ResponseWriter, r *http.Request) error {
	var banner store.Banner
	if err := readJSON(w, r, &banner); err != nil {
		return err
	}
	banner.Color = strings.ToLower(strings.TrimSpace(banner.Color))
	banner.LinkURL = trim(banner.LinkURL, maxLongText)
	banner.Text = trim(banner.Text, maxShortText)
	banner.LinkText = trim(banner.LinkText, maxShortText)
	internal := strings.HasPrefix(banner.LinkURL, "/") && !strings.HasPrefix(banner.LinkURL, "//") && !strings.Contains(banner.LinkURL, `\`)
	switch {
	case !colorPattern.MatchString(banner.Color):
		return fail(unprocessable, "Выберите цвет")
	case banner.Enabled && banner.Text == "":
		return fail(unprocessable, "Напишите текст баннера")
	case banner.LinkURL != "" && !internal && !isHTTPURL(banner.LinkURL):
		return fail(unprocessable, "Ссылка должна начинаться с https://, http:// или /")
	case (banner.LinkURL != "") != (banner.LinkText != ""):
		return fail(unprocessable, "Для ссылки нужны и адрес, и подпись")
	}
	if err := s.store.SaveBanner(r.Context(), banner); err != nil {
		return err
	}
	s.translator.Wake()
	return writeJSON(w, http.StatusOK, banner)
}

func (s *Server) translationStatus(w http.ResponseWriter, r *http.Request) error {
	status, err := s.translator.Status(r.Context())
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, status)
}
