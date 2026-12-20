package web

import (
	"encoding/json"
	"fmt"
	"html"
	"html/template"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/speedware/speedware-tech/internal/config"
	"github.com/speedware/speedware-tech/locales"
)

const (
	routeHome     = "home"
	routeBlog     = "blog"
	routePost     = "post"
	routeNotFound = "notFound"
	siteName      = "Speedware"
)

var staticRoutes = map[string]string{
	"/":                   routeHome,
	"/products":           "products",
	"/products/anyscreen": "anyscreen",
	"/products/fenestra":  "fenestra",
	"/software":           "software",
	"/blog":               routeBlog,
	"/services":           "services",
}

type route struct {
	lang     string
	path     string
	name     string
	slug     string
	admin    bool
	redirect string
}

type pageView struct {
	route  route
	status int
	boot   map[string]any
	site   siteView
	posts  []postView
	post   *postView
}

type pages struct {
	dir     string
	siteURL string
	texts   map[string]locales.Texts
	bodies  map[string]*template.Template
	index   string
}

func loadPages(cfg config.Config) (*pages, error) {
	index, err := os.ReadFile(filepath.Join(cfg.WebDir, "index.html"))
	if err != nil {
		return nil, fmt.Errorf("frontend is not built: %w", err)
	}
	texts, err := locales.Load()
	if err != nil {
		return nil, err
	}
	bodies, err := bodyTemplates(texts)
	if err != nil {
		return nil, err
	}
	return &pages{dir: cfg.WebDir, siteURL: cfg.SiteURL, texts: texts, bodies: bodies, index: string(index)}, nil
}

func localize(lang, target string) string {
	if lang == locales.Default {
		return target
	}
	return strings.TrimSuffix("/"+lang+target, "/")
}

func matchRoute(urlPath string) route {
	result := route{lang: locales.Default, path: urlPath, name: routeNotFound}
	if urlPath == "/admin" || strings.HasPrefix(urlPath, "/admin/") {
		result.admin = true
		return result
	}
	if urlPath == "/index.html" || urlPath == "/404.html" {
		result.redirect = "/"
		return result
	}
	first, rest, _ := strings.Cut(strings.TrimPrefix(urlPath, "/"), "/")
	if locales.Valid(first) {
		result.lang, result.path = first, "/"+rest
	}
	clean := path.Clean(result.path)
	if clean == "/about" {
		result.redirect = localize(result.lang, "/") + "#about"
		return result
	}
	if known, ok := staticRoutes[clean]; ok {
		result.name = known
	} else if slug, ok := strings.CutPrefix(clean, "/blog/"); ok && !strings.Contains(slug, "/") {
		result.name, result.slug = routePost, slug
	}
	canonical := localize(result.lang, clean)
	if result.name != routeNotFound && canonical != urlPath {
		result.redirect = canonical
	}
	result.path = clean
	return result
}

func (p *pages) serveAsset(w http.ResponseWriter, r *http.Request) bool {
	clean := path.Clean(r.URL.Path)
	if clean == "/index.html" || path.Ext(clean) == "" {
		return false
	}
	file := filepath.Join(p.dir, filepath.FromSlash(clean))
	info, err := os.Stat(file)
	if err != nil || info.IsDir() {
		return false
	}
	cache := "no-cache"
	switch {
	case strings.HasPrefix(clean, "/assets/"):
		cache = "public, max-age=31536000, immutable"
	case strings.HasPrefix(clean, "/image/"):
		cache = "public, max-age=86400"
	}
	w.Header().Set("Cache-Control", cache)
	http.ServeFile(w, r, file)
	return true
}

func (p *pages) render(w http.ResponseWriter, view pageView) error {
	head, err := p.head(view)
	if err != nil {
		return err
	}
	body := ""
	if !view.route.admin {
		if body, err = p.body(view); err != nil {
			return err
		}
	}
	page := strings.NewReplacer(
		`<html lang="ru">`, fmt.Sprintf(`<html lang="%s">`, view.route.lang),
		"<title>Speedware</title>", head,
		`<div id="app"></div>`, `<div id="app">`+body+`</div>`,
	).Replace(p.index)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.WriteHeader(view.status)
	_, err = w.Write([]byte(page))
	return err
}

func (p *pages) head(view pageView) (string, error) {
	var out strings.Builder
	tag := func(format string, args ...string) {
		escaped := make([]any, len(args))
		for i, arg := range args {
			escaped[i] = html.EscapeString(arg)
		}
		fmt.Fprintf(&out, format+"\n  ", escaped...)
	}
	if view.route.admin {
		tag("<title>%s</title>", "Админ-панель · "+siteName)
		tag(`<meta name="robots" content="noindex"/>`)
		return out.String(), nil
	}

	lang, name := view.route.lang, view.route.name
	meta := p.texts[lang].Meta(name)
	if view.post != nil {
		meta = locales.Meta{Title: view.post.Title, Description: view.post.Excerpt}
	}
	title := meta.Title
	if name != routeHome {
		title += " · " + siteName
	}
	tag("<title>%s</title>", title)
	if name == routeNotFound {
		tag(`<meta name="robots" content="noindex"/>`)
	} else {
		langs := routeLangs(name)
		if len(langs) == 1 {
			lang = langs[0]
		}
		link := func(lang string) string { return p.siteURL + localize(lang, view.route.path) }
		kind := "website"
		if view.post != nil {
			kind = "article"
		}
		tag(`<meta name="description" content="%s"/>`, meta.Description)
		tag(`<link rel="canonical" href="%s"/>`, link(lang))
		for _, alternate := range alternates(langs) {
			tag(`<link rel="alternate" hreflang="%s" href="%s"/>`, alternate.code, link(alternate.lang))
		}
		tag(`<meta property="og:site_name" content="%s"/>`, siteName)
		tag(`<meta property="og:type" content="%s"/>`, kind)
		tag(`<meta property="og:title" content="%s"/>`, meta.Title)
		tag(`<meta property="og:description" content="%s"/>`, meta.Description)
		tag(`<meta property="og:url" content="%s"/>`, link(lang))
		tag(`<meta property="og:image" content="%s"/>`, p.siteURL+image(view))
		tag(`<meta name="twitter:card" content="summary_large_image"/>`)
		script, err := jsonScript(p.structuredData(view, meta, link(lang)))
		if err != nil {
			return "", err
		}
		out.WriteString(script + "\n  ")
	}
	boot, err := json.Marshal(view.boot)
	if err != nil {
		return "", err
	}
	fmt.Fprintf(&out, `<script type="application/json" id="boot">%s</script>`, boot)
	return out.String(), nil
}
