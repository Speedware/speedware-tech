package web

import (
	"bytes"
	"context"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/speedware/speedware-tech/internal/auth"
	"github.com/speedware/speedware-tech/internal/config"
	"github.com/speedware/speedware-tech/internal/files"
	"github.com/speedware/speedware-tech/internal/store"
	"github.com/speedware/speedware-tech/internal/translate"
	"github.com/speedware/speedware-tech/locales"
)

const (
	indexPage = `<!doctype html><html lang="ru"><head><title>Speedware</title></head><body><div id="app"></div></body></html>`
	pngHeader = "\x89PNG\r\n\x1a\n"
)

type client struct {
	t      *testing.T
	base   string
	cookie string
}

type result struct {
	status int
	header http.Header
	body   string
}

func (c *client) send(method, path string, body io.Reader, headers map[string]string) result {
	c.t.Helper()
	req, err := http.NewRequest(method, c.base+path, body)
	if err != nil {
		c.t.Fatal(err)
	}
	if c.cookie != "" {
		req.Header.Set("Cookie", c.cookie)
	}
	for key, value := range headers {
		req.Header.Set(key, value)
	}
	res, err := http.DefaultTransport.RoundTrip(req)
	if err != nil {
		c.t.Fatal(err)
	}
	defer res.Body.Close()
	data, err := io.ReadAll(res.Body)
	if err != nil {
		c.t.Fatal(err)
	}
	return result{res.StatusCode, res.Header, string(data)}
}

func (c *client) get(path string) result { return c.send(http.MethodGet, path, nil, nil) }

func (c *client) json(method, path string, value any, headers map[string]string) result {
	data, err := json.Marshal(value)
	if err != nil {
		c.t.Fatal(err)
	}
	return c.send(method, path, bytes.NewReader(data), headers)
}

func (c *client) upload(method, path string, fields map[string]string, field, name, data string) result {
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	for key, value := range fields {
		form.WriteField(key, value)
	}
	if field != "" {
		part, err := form.CreateFormFile(field, name)
		if err != nil {
			c.t.Fatal(err)
		}
		io.WriteString(part, data)
	}
	form.Close()
	return c.send(method, path, &body, map[string]string{"Content-Type": form.FormDataContentType()})
}

func (c *client) login(password, ip string) result {
	return c.json(http.MethodPost, "/api/admin/login", map[string]string{"login": "admin", "password": password}, map[string]string{"X-Forwarded-For": ip})
}

func (c *client) anonymous() *client { return &client{t: c.t, base: c.base} }

func want(t *testing.T, got result, status int) result {
	t.Helper()
	if got.status != status {
		t.Fatalf("status %d, want %d: %.300s", got.status, status, got.body)
	}
	return got
}

func contains(t *testing.T, body string, parts ...string) {
	t.Helper()
	for _, part := range parts {
		if !strings.Contains(body, part) {
			t.Fatalf("missing %q in %.1500s", part, body)
		}
	}
}

func lacks(t *testing.T, body string, parts ...string) {
	t.Helper()
	for _, part := range parts {
		if strings.Contains(body, part) {
			t.Fatalf("unexpected %q", part)
		}
	}
}

func decode(t *testing.T, body string) map[string]any {
	t.Helper()
	value := map[string]any{}
	if err := json.Unmarshal([]byte(body), &value); err != nil {
		t.Fatal(err)
	}
	return value
}

type fakeTranslator struct {
	mu     sync.Mutex
	fail   bool
	chars  int
	langs  map[string]int
	server *httptest.Server
}

func newFakeTranslator(t *testing.T) *fakeTranslator {
	fake := &fakeTranslator{langs: map[string]int{}}
	fake.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Target, Format string
			Q              []string
		}
		json.NewDecoder(r.Body).Decode(&body)
		fake.mu.Lock()
		defer fake.mu.Unlock()
		if fake.fail || r.URL.Path != "/translate" {
			w.WriteHeader(http.StatusInternalServerError)
			io.WriteString(w, `{"error":"out of memory"}`)
			return
		}
		for i, text := range body.Q {
			fake.chars += len([]rune(text))
			fake.langs[body.Target]++
			body.Q[i] = body.Target + ":" + text
			if body.Format == "html" {
				body.Q[i] = strings.NewReplacer("docker compose", "докер компоуз", "Раздел", body.Target+" Section<script>x</script>").Replace(text)
			}
		}
		json.NewEncoder(w).Encode(map[string]any{"translatedText": body.Q})
	}))
	t.Cleanup(fake.server.Close)
	return fake
}

func newTestServer(t *testing.T, translateURL string) (*client, string) {
	t.Helper()
	databaseURL := os.Getenv("TEST_DATABASE_URL")
	if parsed, err := url.Parse(databaseURL); databaseURL == "" || err != nil || !strings.HasSuffix(parsed.Path, "_test") {
		t.Skip("TEST_DATABASE_URL must point to a database named *_test")
	}
	ctx := context.Background()
	st, err := store.Open(ctx, databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(st.Pool.Close)
	if _, err := st.Pool.Exec(ctx, "DROP SCHEMA public CASCADE; CREATE SCHEMA public"); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for range 2 {
		wg.Go(func() {
			if err := st.Migrate(ctx); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()

	webDir, dataDir := t.TempDir(), t.TempDir()
	os.Mkdir(filepath.Join(webDir, "assets"), 0o755)
	for name, data := range map[string]string{"index.html": indexPage, "assets/app.js": "1", "favicon.svg": "<svg/>"} {
		if err := os.WriteFile(filepath.Join(webDir, name), []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	authService := auth.New(st.Pool)
	if ok, err := authService.EnsureAdmin(ctx, "admin", "first-password"); err != nil || !ok {
		t.Fatal(ok, err)
	}
	storage, err := files.New(dataDir)
	if err != nil {
		t.Fatal(err)
	}
	cfg := config.Config{WebDir: webDir, SiteURL: "https://speedware.tech", MaxUploadMB: 1, TrustProxy: 1}
	translator := translate.New(st, translateURL)
	translateCtx, stop := context.WithCancel(ctx)
	var running sync.WaitGroup
	running.Go(func() { translator.Run(translateCtx) })
	t.Cleanup(func() { stop(); running.Wait() })
	handler, err := New(cfg, st, authService, storage, translator)
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	return &client{t: t, base: server.URL}, dataDir
}

func TestServer(t *testing.T) {
	c, dataDir := newTestServer(t, "")
	stored := func() int {
		entries, err := os.ReadDir(filepath.Join(dataDir, "files"))
		if err != nil {
			t.Fatal(err)
		}
		return len(entries)
	}

	t.Run("pages", func(t *testing.T) {
		for _, path := range []string{"/", "/en", "/de", "/it/services", "/products", "/products/anyscreen", "/it/products/fenestra", "/en/software", "/de/blog", "/blog/rustdesk-server", "/en/blog/rustdesk-server", "/services", "/admin", "/admin/posts/1", "/healthz", "/favicon.svg", "/assets/app.js"} {
			want(t, c.get(path), http.StatusOK)
		}
		for _, path := range []string{"/nope", "/products/finman", "/en/nope", "/fr", "/sr", "/blog/nope", "/assets/nope.js", "/software/1/download", "/software/99999999999/download", "/api/nope", "/api/posts/nope", "/uploads/nope.png"} {
			want(t, c.get(path), http.StatusNotFound)
		}
		want(t, c.send(http.MethodPost, "/", nil, nil), http.StatusMethodNotAllowed)
		for from, to := range map[string]string{"/index.html": "/", "/en/": "/en", "/products/": "/products", "/de/blog/": "/de/blog", "/about": "/#about", "/en/about/": "/en#about"} {
			if got := want(t, c.get(from), http.StatusMovedPermanently).header.Get("Location"); got != to {
				t.Fatalf("%s redirects to %s, want %s", from, got, to)
			}
		}
	})

	t.Run("language metadata", func(t *testing.T) {
		contains(t, c.get("/en/products").body, `<html lang="en">`, "<title>Products for business and everyday tasks · Speedware</title>",
			`<link rel="canonical" href="https://speedware.tech/en/products"/>`, `hreflang="it" href="https://speedware.tech/it/products"`, `"lang":"en"`)
		contains(t, c.get("/de/products/fenestra").body, `href="https://speedware.tech/de/products/fenestra"`, "<title>Fenestra: Linux-Web-Kiosk als Live-USB · Speedware</title>")
		contains(t, c.get("/api/posts").body, `"cover":"/image/blog/rustdesk-server.jpg"`)
	})

	t.Run("search engines", func(t *testing.T) {
		contains(t, c.get("/robots.txt").body, "Disallow: /admin", "Sitemap: https://speedware.tech/sitemap.xml")
		res := want(t, c.get("/sitemap.xml"), http.StatusOK)
		var parsed struct {
			URLs []struct {
				Loc string `xml:"loc"`
			} `xml:"url"`
		}
		if err := xml.Unmarshal([]byte(res.body), &parsed); err != nil {
			t.Fatal(err)
		}
		if want := (len(staticRoutes)-1)*len(locales.Langs) + 2; len(parsed.URLs) != want {
			t.Fatalf("sitemap has %d addresses, want %d", len(parsed.URLs), want)
		}
		contains(t, res.body, "<loc>https://speedware.tech/blog/rustdesk-server</loc>", `hreflang="x-default" href="https://speedware.tech/products/fenestra"`)
		lacks(t, res.body, "/en/blog", "/admin")
		for _, entry := range parsed.URLs {
			page := want(t, c.get(strings.TrimPrefix(entry.Loc, "https://speedware.tech")), http.StatusOK).body
			contains(t, page, `rel="canonical" href="`+entry.Loc+`"`, "<h1>", `name="description"`, `property="og:image"`)
			_, data, _ := strings.Cut(page, `<script type="application/ld+json">`)
			data, _, _ = strings.Cut(data, "</script>")
			if graph := decode(t, data)["@graph"].([]any); len(graph) < 2 {
				t.Fatalf("%s has no structured data", entry.Loc)
			}
		}
		contains(t, c.get("/blog/rustdesk-server").body, `"@type":"BlogPosting"`, `<article lang="ru">`, "<pre>")
		contains(t, c.get("/services").body, "Bambu Lab")
		contains(t, c.get("/en/blog").body, `rel="canonical" href="https://speedware.tech/blog"`)
		lacks(t, c.get("/admin").body, "<h1>")
		if c.get("/api/site").header.Get("X-Robots-Tag") != "noindex" {
			t.Fatal("api is indexed")
		}
	})

	t.Run("product catalog", func(t *testing.T) {
		texts, err := locales.Load()
		if err != nil {
			t.Fatal(err)
		}
		for _, lang := range locales.Langs {
			for _, group := range productGroups {
				for _, id := range group.Items {
					if texts[lang].String("products", id, "text") == "" {
						t.Fatalf("%s has no text for %s", lang, id)
					}
				}
			}
		}
	})

	t.Run("admin is closed", func(t *testing.T) {
		want(t, c.get("/api/admin/posts"), http.StatusUnauthorized)
		want(t, c.json(http.MethodPut, "/api/admin/banner", map[string]any{}, nil), http.StatusUnauthorized)
		want(t, c.upload(http.MethodPost, "/api/admin/software", map[string]string{"name": "x"}, "file", "a.bin", "x"), http.StatusUnauthorized)
		if stored() != 0 {
			t.Fatal("anonymous upload was stored")
		}
	})

	t.Run("login", func(t *testing.T) {
		for range 5 {
			want(t, c.login("wrong", "10.0.0.1"), http.StatusUnauthorized)
		}
		want(t, c.login("first-password", "10.0.0.1"), http.StatusTooManyRequests)
		header := want(t, c.login("first-password", "10.0.0.2"), http.StatusOK).header.Get("Set-Cookie")
		contains(t, header, "HttpOnly", "SameSite=Lax")
		c.cookie, _, _ = strings.Cut(header, ";")
		want(t, c.get("/api/admin/me"), http.StatusOK)
	})

	t.Run("cross origin", func(t *testing.T) {
		for _, headers := range []map[string]string{{"Sec-Fetch-Site": "cross-site"}, {"Origin": "https://evil.example"}} {
			want(t, c.json(http.MethodPut, "/api/admin/banner", map[string]any{}, headers), http.StatusForbidden)
		}
	})

	t.Run("posts", func(t *testing.T) {
		body := "## Раздел\n\n<script>alert(1)</script>\n\n[x](javascript:alert(1))\n\n| a | b |\n| - | - |\n| 1 | 2 |"
		post := map[string]any{"title": "Тестовая статья", "body": body}
		want(t, c.json(http.MethodPost, "/api/admin/posts", map[string]any{"title": " "}, nil), http.StatusUnprocessableEntity)
		created := decode(t, want(t, c.json(http.MethodPost, "/api/admin/posts", post, nil), http.StatusOK).body)
		edit := fmt.Sprintf("/api/admin/posts/%v", created["id"])
		want(t, c.anonymous().get("/blog/testovaya-statya"), http.StatusNotFound)
		want(t, c.anonymous().get("/api/posts/testovaya-statya"), http.StatusNotFound)
		want(t, c.get("/blog/testovaya-statya"), http.StatusOK)

		post["slug"], post["published"] = "test", true
		for _, cover := range []string{"https://evil.example/x.png", "/uploads/../x.png", "javascript:alert(1)"} {
			post["cover"] = cover
			want(t, c.json(http.MethodPut, edit, post, nil), http.StatusUnprocessableEntity)
		}
		cover := decode(t, want(t, c.upload(http.MethodPost, "/api/admin/images", nil, "image", "x.png", pngHeader), http.StatusOK).body)["url"].(string)
		post["cover"] = cover
		want(t, c.json(http.MethodPut, edit, post, nil), http.StatusOK)
		view := decode(t, want(t, c.anonymous().get("/api/posts/test?lang=en"), http.StatusOK).body)
		if view["id"] != nil || view["cover"] != cover {
			t.Fatalf("unexpected view: %v", view)
		}
		html := view["html"].(string)
		contains(t, html, `<h2 id="razdel">Раздел</h2>`, "<table>")
		lacks(t, html, "<script", "javascript:")
		page := c.anonymous().get("/en/blog/test").body
		contains(t, page, "<title>Тестовая статья · Speedware</title>", `rel="canonical" href="https://speedware.tech/blog/test"`,
			`property="og:image" content="https://speedware.tech`+cover+`"`)
		lacks(t, page, "<script>alert", `hreflang="en"`)

		want(t, c.json(http.MethodPost, "/api/admin/posts", map[string]any{"slug": "test", "title": "Другая"}, nil), http.StatusUnprocessableEntity)
		want(t, c.send(http.MethodDelete, edit, nil, nil), http.StatusOK)
		want(t, c.get("/blog/test"), http.StatusNotFound)
	})

	t.Run("images", func(t *testing.T) {
		want(t, c.upload(http.MethodPost, "/api/admin/images", nil, "image", "x.png", "<script>"), http.StatusUnprocessableEntity)
		res := want(t, c.upload(http.MethodPost, "/api/admin/images", nil, "image", "x.html", pngHeader), http.StatusOK)
		image := want(t, c.get(decode(t, res.body)["url"].(string)), http.StatusOK)
		if image.header.Get("Content-Type") != "image/png" {
			t.Fatal(image.header)
		}
		want(t, c.get("/uploads/"), http.StatusNotFound)
	})

	t.Run("software", func(t *testing.T) {
		fields := func(extra ...string) map[string]string {
			value := map[string]string{"name": "Редактор", "category": "office", "published": "true", "description": "Текст"}
			for i := 0; i < len(extra); i += 2 {
				value[extra[i]] = extra[i+1]
			}
			return value
		}
		const path = "/api/admin/software"
		want(t, c.upload(http.MethodPost, path, fields(), "", "", ""), http.StatusUnprocessableEntity)
		want(t, c.upload(http.MethodPost, path, fields("url", "javascript:alert(1)"), "", "", ""), http.StatusUnprocessableEntity)
		want(t, c.upload(http.MethodPost, path, fields("category", "x"), "file", "a.exe", "one"), http.StatusUnprocessableEntity)
		want(t, c.upload(http.MethodPost, path, fields(), "file", "big.exe", strings.Repeat("x", 1<<20+1)), http.StatusUnprocessableEntity)
		if stored() != 0 {
			t.Fatal("rejected files were kept")
		}

		created := decode(t, want(t, c.upload(http.MethodPost, path, fields(), "file", "Установщик.exe", "one"), http.StatusOK).body)
		item, download := fmt.Sprintf("%s/%v", path, created["id"]), fmt.Sprintf("/software/%v/download", created["id"])
		file := want(t, c.get(download), http.StatusOK)
		if file.body != "one" || file.header.Get("Content-Type") != "application/octet-stream" {
			t.Fatal(file)
		}
		contains(t, file.header.Get("Content-Disposition"), "attachment", url.PathEscape("Установщик.exe"))
		want(t, c.send(http.MethodGet, download, nil, map[string]string{"Range": "bytes=1-"}), http.StatusPartialContent)
		if got := decode(t, c.get(item).body)["downloads"]; got != 1.0 {
			t.Fatalf("downloads %v, want 1", got)
		}

		want(t, c.upload(http.MethodPut, item, fields(), "file", "b.exe", "two"), http.StatusOK)
		if got := c.get(download).body; got != "two" || stored() != 1 {
			t.Fatal(got, stored())
		}
		want(t, c.upload(http.MethodPut, item, fields("category", "fenestra"), "", "", ""), http.StatusOK)
		contains(t, c.get("/products/fenestra").body, `<a href="`+download+`">`)
		contains(t, c.get("/api/site?lang=it").body, "Редактор", "Текст")
		want(t, c.upload(http.MethodPut, item, fields("published", "false"), "", "", ""), http.StatusOK)
		want(t, c.get(download), http.StatusNotFound)
		lacks(t, c.get("/api/site").body, `"name":"Редактор"`)
		want(t, c.send(http.MethodDelete, item, nil, nil), http.StatusOK)
		if stored() != 0 {
			t.Fatal("file was not removed")
		}
	})

	t.Run("categories", func(t *testing.T) {
		const path = "/api/admin/categories"
		category := func(name, icon string) map[string]string {
			return map[string]string{"name": name, "text": "Антивирусы", "icon": icon}
		}
		want(t, c.anonymous().json(http.MethodPost, path, category("Защита", "shield"), nil), http.StatusUnauthorized)
		contains(t, c.get("/api/site?lang=en").body, `"id":"office","name":"Office","text":"Documents, spreadsheets, slides"`)
		for _, broken := range []map[string]string{category(" ", "shield"), category("Защита", "<svg>"), category("офис", "office")} {
			want(t, c.json(http.MethodPost, path, broken, nil), http.StatusUnprocessableEntity)
		}
		created := decode(t, want(t, c.json(http.MethodPost, path, category("Защита", "shield"), nil), http.StatusOK).body)
		want(t, c.json(http.MethodPost, path, category("Защита", "shield"), nil), http.StatusUnprocessableEntity)
		iso := decode(t, want(t, c.json(http.MethodPost, path, category("Fenestra", "folder"), nil), http.StatusOK).body)
		if iso["slug"] == isoCategory {
			t.Fatal("category shadows the ISO section")
		}
		item := fmt.Sprintf("%s/%v", path, created["id"])
		want(t, c.json(http.MethodPut, item, category("Безопасность", "shield"), nil), http.StatusOK)
		contains(t, c.get("/software").body, "<h2>Безопасность</h2><p>Антивирусы</p>", `"id":"zaschita"`)

		fields := map[string]string{"name": "Сканер", "category": "zaschita", "published": "true", "url": "https://example.com"}
		program := decode(t, want(t, c.upload(http.MethodPost, "/api/admin/software", fields, "", "", ""), http.StatusOK).body)
		want(t, c.send(http.MethodDelete, item, nil, nil), http.StatusUnprocessableEntity)
		want(t, c.send(http.MethodDelete, fmt.Sprintf("/api/admin/software/%v", program["id"]), nil, nil), http.StatusOK)
		want(t, c.send(http.MethodDelete, item, nil, nil), http.StatusOK)
		lacks(t, c.get("/software").body, "Безопасность")
		want(t, c.upload(http.MethodPost, "/api/admin/software", fields, "", "", ""), http.StatusUnprocessableEntity)
	})

	t.Run("messages", func(t *testing.T) {
		const admin = "/api/admin/messages"
		guest := c.anonymous()
		send := func(ip string, extra map[string]string) result {
			body := map[string]string{"topic": "printing", "name": " Анна ", "contact": "@anna_test", "text": "Нужна деталь <b>"}
			for key, value := range extra {
				body[key] = value
			}
			return guest.json(http.MethodPost, "/api/messages", body, map[string]string{"X-Forwarded-For": ip})
		}
		for _, broken := range []map[string]string{{"contact": " "}, {"text": " "}, {"topic": "x"}} {
			want(t, send("10.1.0.1", broken), http.StatusUnprocessableEntity)
		}
		want(t, send("10.1.0.1", map[string]string{"website": "spam"}), http.StatusOK)
		want(t, guest.json(http.MethodPost, "/api/messages", map[string]string{}, map[string]string{"Origin": "https://evil.example"}), http.StatusForbidden)
		want(t, guest.get(admin), http.StatusUnauthorized)
		if body := c.get(admin).body; strings.TrimSpace(body) != "[]" {
			t.Fatal(body)
		}
		for range messageLimit {
			want(t, send("10.1.0.1", nil), http.StatusOK)
		}
		want(t, send("10.1.0.1", nil), http.StatusTooManyRequests)
		want(t, send("10.1.0.2", nil), http.StatusOK)
		contains(t, c.get("/api/admin/me").body, `"unread":6`)
		contains(t, c.get(admin).body, `"id":6,"topic":"printing","name":"Анна","contact":"@anna_test"`)
		want(t, guest.json(http.MethodPut, admin+"/6", map[string]bool{"seen": true}, nil), http.StatusUnauthorized)
		want(t, c.json(http.MethodPut, admin+"/6", map[string]bool{"seen": true}, nil), http.StatusOK)
		want(t, guest.send(http.MethodDelete, admin+"/5", nil, nil), http.StatusUnauthorized)
		want(t, c.send(http.MethodDelete, admin+"/5", nil, nil), http.StatusOK)
		contains(t, c.get("/api/admin/me").body, `"unread":4`)
	})

	t.Run("banner", func(t *testing.T) {
		banner := func(extra map[string]any) map[string]any {
			value := map[string]any{"enabled": true, "color": "#FACC15", "linkUrl": "/blog", "text": "</script><b>Скидка</b>", "linkText": "Подробнее"}
			for key, item := range extra {
				value[key] = item
			}
			return value
		}
		const path = "/api/admin/banner"
		for _, extra := range []map[string]any{{"color": "red;x"}, {"linkUrl": "//evil.example"}, {"linkUrl": "javascript:alert(1)"}, {"text": " "}} {
			want(t, c.json(http.MethodPut, path, banner(extra), nil), http.StatusUnprocessableEntity)
		}
		want(t, c.json(http.MethodPut, path, banner(nil), nil), http.StatusOK)
		contains(t, c.get("/de/services").body, "Скидка", `"color":"#facc15"`)
		page := c.get("/services").body
		contains(t, page, "Скидка")
		lacks(t, page, "</script><b>")
		want(t, c.json(http.MethodPut, path, banner(map[string]any{"enabled": false}), nil), http.StatusOK)
		contains(t, c.get("/services").body, `"banner":null`)
	})

	t.Run("password", func(t *testing.T) {
		old := *c
		change := func(current string) result {
			return c.json(http.MethodPut, "/api/admin/password", map[string]string{"current": current, "password": "second-password"}, nil)
		}
		want(t, change("wrong"), http.StatusUnprocessableEntity)
		c.cookie, _, _ = strings.Cut(want(t, change("first-password"), http.StatusOK).header.Get("Set-Cookie"), ";")
		want(t, c.get("/api/admin/me"), http.StatusOK)
		want(t, old.get("/api/admin/me"), http.StatusUnauthorized)
		want(t, c.login("first-password", "10.0.0.3"), http.StatusUnauthorized)
		want(t, c.login("second-password", "10.0.0.3"), http.StatusOK)
		want(t, c.json(http.MethodPost, "/api/admin/logout", nil, nil), http.StatusOK)
		want(t, c.get("/api/admin/me"), http.StatusUnauthorized)
	})
}

func TestTranslation(t *testing.T) {
	fake := newFakeTranslator(t)
	c, _ := newTestServer(t, fake.server.URL)
	c.cookie, _, _ = strings.Cut(want(t, c.login("first-password", "10.0.0.1"), http.StatusOK).header.Get("Set-Cookie"), ";")
	state := func() map[string]any { return decode(t, c.get("/api/admin/translation").body) }
	wait := func(done func(map[string]any) bool) {
		t.Helper()
		for deadline := time.Now().Add(20 * time.Second); ; time.Sleep(20 * time.Millisecond) {
			got := state()
			if done(got) {
				return
			}
			if time.Now().After(deadline) {
				t.Fatalf("translation is stuck: %v", got)
			}
		}
	}
	complete := func(got map[string]any) bool { return got["error"] == "" && got["ready"] == got["total"] }
	wait(complete)

	body := "## Раздел\n\nЗапустите `docker compose up` и [откройте](https://example.com)\n\n```\ndocker compose down # Раздел\n```\n\n| Раздел |\n| - |\n| 1 |"
	post := map[string]any{"slug": "test", "title": "Статья", "excerpt": "Описание", "body": body, "published": true}
	want(t, c.json(http.MethodPost, "/api/admin/posts", post, nil), http.StatusOK)
	want(t, c.json(http.MethodPut, "/api/admin/banner", map[string]any{"enabled": true, "color": "#6a43db", "text": "Привет"}, nil), http.StatusOK)
	wait(complete)

	view := decode(t, c.get("/api/posts/test?lang=en").body)
	html := view["html"].(string)
	if view["title"] != "en:Статья" || view["translated"] != true {
		t.Fatalf("unexpected view: %v", view)
	}
	contains(t, html, `<h2 id="razdel">en Section</h2>`, "<code>docker compose up</code>", `href="https://example.com"`, "docker compose down # Раздел", `<div class="table-wrap"><table>`)
	lacks(t, html, "<script", "keep-", "докер")
	contains(t, fmt.Sprint(view["toc"]), "en Section")
	contains(t, c.get("/en/blog").body, "en:Статья", "en:Описание", `"text":"en:Привет"`)
	contains(t, c.get("/it").body, "it:Привет")
	contains(t, c.get("/en/blog/test").body, "<article><h1>en:Статья", `rel="canonical" href="https://speedware.tech/blog/test"`)
	contains(t, c.get("/blog/test").body, `<article lang="ru"><h1>Статья`)

	fake.mu.Lock()
	chars := fake.chars
	if len(fake.langs) != len(locales.Langs)-1 {
		t.Fatalf("translated to %v", fake.langs)
	}
	fake.mu.Unlock()
	post["slug"], post["body"] = "test-2", body+"\n\nНовый абзац"
	want(t, c.json(http.MethodPost, "/api/admin/posts", post, nil), http.StatusOK)
	wait(complete)
	fake.mu.Lock()
	if spent := fake.chars - chars; spent > 200 {
		t.Fatalf("unchanged text was translated again: %d characters", spent)
	}
	fake.fail = true
	fake.mu.Unlock()

	want(t, c.json(http.MethodPut, "/api/admin/banner", map[string]any{"enabled": true, "color": "#6a43db", "text": "Другой текст"}, nil), http.StatusOK)
	wait(func(got map[string]any) bool {
		return strings.Contains(got["error"].(string), "out of memory")
	})
	contains(t, c.get("/en").body, `"text":"Другой текст"`)
}

func TestTranslationMigration(t *testing.T) {
	c, _ := newTestServer(t, "")
	ctx := context.Background()
	st, err := store.Open(ctx, os.Getenv("TEST_DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Pool.Close()
	if _, err := st.Pool.Exec(ctx, `DROP TABLE translations;
		DELETE FROM migrations WHERE name = 'migrations/004_translations.sql';
		ALTER TABLE software ALTER COLUMN description DROP DEFAULT;
		ALTER TABLE software ALTER COLUMN description TYPE jsonb USING '{}'::jsonb;
		INSERT INTO software (category, name, url, description) VALUES ('office', 'A', 'https://a.example', '{"ru": "Текст", "it": "Testo"}'), ('office', 'B', 'https://b.example', '{"en": "Only"}');
		INSERT INTO settings (key, value) VALUES ('banner', '{"enabled": true, "color": "#6a43db", "linkUrl": "/blog", "text": {"ru": "Привет", "en": "Hello"}, "linkText": {"ru": "Читать", "en": "Read"}}')`); err != nil {
		t.Fatal(err)
	}
	if err := st.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	contains(t, c.get("/api/site").body, `"text":"Привет"`, `"linkText":"Читать"`, "Текст", "Only")
	contains(t, c.get("/api/site?lang=en").body, `"text":"Hello"`, `"linkText":"Read"`, "Текст")
	contains(t, c.get("/api/site?lang=it").body, "Testo", "Привет")
}
