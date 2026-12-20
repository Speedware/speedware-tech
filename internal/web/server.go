package web

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/speedware/speedware-tech/internal/auth"
	"github.com/speedware/speedware-tech/internal/config"
	"github.com/speedware/speedware-tech/internal/files"
	"github.com/speedware/speedware-tech/internal/store"
	"github.com/speedware/speedware-tech/internal/translate"
)

const (
	cookieName   = "sid"
	maxJSONBytes = 4 << 20
	csp          = "default-src 'self'; script-src 'self'; style-src 'self'; " +
		"img-src 'self' https: data:; object-src 'none'; " +
		"base-uri 'self'; form-action 'self'; frame-ancestors 'none'"
)

type Server struct {
	cfg        config.Config
	store      *store.Store
	auth       *auth.Service
	files      *files.Storage
	translator *translate.Service
	pages      *pages
	messages   *auth.Limiter
}

type handler func(w http.ResponseWriter, r *http.Request) error

type apiError struct {
	status  int
	message string
}

func (e apiError) Error() string { return e.message }

func fail(status int, message string) error { return apiError{status, message} }

func New(cfg config.Config, st *store.Store, authService *auth.Service, storage *files.Storage, translator *translate.Service) (http.Handler, error) {
	pages, err := loadPages(cfg)
	if err != nil {
		return nil, err
	}
	s := &Server{cfg: cfg, store: st, auth: authService, files: storage, translator: translator, pages: pages, messages: auth.NewLimiter(messageLimit, messageWindow)}

	mux := http.NewServeMux()
	public := func(pattern string, h handler) { mux.Handle(pattern, handle(h)) }
	admin := func(pattern string, h handler) { mux.Handle(pattern, handle(s.requireAdmin(h))) }

	public("GET /api/site", s.getSite)
	public("GET /api/posts", s.getPosts)
	public("GET /api/posts/{slug}", s.getPost)
	public("GET /software/{id}/download", s.download)
	public("POST /api/messages", s.sendMessage)
	public("POST /api/admin/login", s.login)

	admin("GET /api/admin/me", s.me)
	admin("POST /api/admin/logout", s.logout)
	admin("PUT /api/admin/password", s.changePassword)
	admin("GET /api/admin/posts", s.adminPosts)
	admin("GET /api/admin/posts/{id}", s.adminPost)
	admin("POST /api/admin/posts", s.savePost)
	admin("PUT /api/admin/posts/{id}", s.savePost)
	admin("DELETE /api/admin/posts/{id}", s.deletePost)
	admin("POST /api/admin/preview", s.preview)
	admin("POST /api/admin/images", s.uploadImage)
	admin("GET /api/admin/software", s.adminSoftware)
	admin("GET /api/admin/software/{id}", s.adminSoftwareItem)
	admin("POST /api/admin/software", s.saveSoftware)
	admin("PUT /api/admin/software/{id}", s.saveSoftware)
	admin("DELETE /api/admin/software/{id}", s.deleteSoftware)
	admin("GET /api/admin/categories", s.adminCategories)
	admin("POST /api/admin/categories", s.saveCategory)
	admin("PUT /api/admin/categories/{id}", s.saveCategory)
	admin("DELETE /api/admin/categories/{id}", s.deleteCategory)
	admin("GET /api/admin/messages", s.adminMessages)
	admin("PUT /api/admin/messages/{id}", s.markMessage)
	admin("DELETE /api/admin/messages/{id}", s.deleteMessage)
	admin("GET /api/admin/banner", s.adminBanner)
	admin("PUT /api/admin/banner", s.saveBanner)
	admin("GET /api/admin/translation", s.translationStatus)
	public("/api/", func(http.ResponseWriter, *http.Request) error {
		return fail(http.StatusNotFound, "Не найдено")
	})

	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		if err := st.Pool.Ping(r.Context()); err != nil {
			http.Error(w, "database unavailable", http.StatusServiceUnavailable)
			return
		}
		w.Write([]byte("ok"))
	})
	mux.HandleFunc("GET /robots.txt", s.robots)
	public("GET /sitemap.xml", s.sitemap)
	mux.Handle("GET /uploads/{name}", s.uploads())
	public("/", s.page)

	return secure(http.NewCrossOriginProtection().Handler(mux)), nil
}

func secure(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header := w.Header()
		header.Set("Content-Security-Policy", csp)
		header.Set("X-Content-Type-Options", "nosniff")
		header.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		next.ServeHTTP(w, r)
	})
}

func handle(h handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") {
			w.Header().Set("Cache-Control", "no-store")
			w.Header().Set("X-Robots-Tag", "noindex")
		}
		err := h(w, r)
		if err == nil {
			return
		}
		var known apiError
		var tooLarge *http.MaxBytesError
		switch {
		case errors.As(err, &known):
		case errors.Is(err, store.ErrNotFound):
			known = apiError{http.StatusNotFound, "Не найдено"}
		case errors.As(err, &tooLarge):
			known = apiError{http.StatusRequestEntityTooLarge, "Слишком большой запрос"}
		case errors.Is(err, context.Canceled):
			return
		default:
			slog.Error("request failed", "method", r.Method, "path", r.URL.Path, "error", err)
			known = apiError{http.StatusInternalServerError, "Внутренняя ошибка сервера"}
		}
		writeJSON(w, known.status, map[string]string{"error": known.message})
	})
}

func writeJSON(w http.ResponseWriter, status int, value any) error {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	return json.NewEncoder(w).Encode(value)
}

func readJSON(w http.ResponseWriter, r *http.Request, target any) error {
	err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxJSONBytes)).Decode(target)
	var tooLarge *http.MaxBytesError
	if err != nil && !errors.As(err, &tooLarge) {
		return fail(http.StatusBadRequest, "Некорректный запрос")
	}
	return err
}

func (s *Server) clientIP(r *http.Request) string {
	forwarded := strings.Split(strings.Join(r.Header.Values("X-Forwarded-For"), ","), ",")
	if index := len(forwarded) - s.cfg.TrustProxy; s.cfg.TrustProxy > 0 && index >= 0 {
		if ip := net.ParseIP(strings.TrimSpace(forwarded[index])); ip != nil {
			return ip.String()
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func (s *Server) setSession(w http.ResponseWriter, r *http.Request, token string, ttl time.Duration) {
	maxAge := int(ttl.Seconds())
	if token == "" {
		maxAge = -1
	}
	http.SetCookie(w, &http.Cookie{
		Name:     cookieName,
		Value:    token,
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   r.TLS != nil || strings.HasPrefix(r.Header.Get("X-Forwarded-Proto"), "https"),
		SameSite: http.SameSiteLaxMode,
	})
}

func sessionToken(r *http.Request) string {
	cookie, err := r.Cookie(cookieName)
	if err != nil {
		return ""
	}
	return cookie.Value
}

type adminKey struct{}

func (s *Server) requireAdmin(next handler) handler {
	return func(w http.ResponseWriter, r *http.Request) error {
		admin, err := s.auth.Current(r.Context(), sessionToken(r))
		if err != nil {
			return err
		}
		if admin == nil {
			return fail(http.StatusUnauthorized, "Сеанс истёк, войдите снова")
		}
		return next(w, r.WithContext(context.WithValue(r.Context(), adminKey{}, admin)))
	}
}

func currentAdmin(r *http.Request) *auth.Admin {
	return r.Context().Value(adminKey{}).(*auth.Admin)
}
