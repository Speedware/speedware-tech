package web

import (
	_ "embed"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"html/template"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/speedware/speedware-tech/locales"
)

const (
	contactEmail = "hub@speedware.tech"
	defaultImage = "/image/og.png"
)

//go:embed body.html
var bodySource string

type bodyData struct {
	Name     string
	Site     siteView
	Posts    []postView
	Post     *postView
	PostHTML template.HTML
}

func bodyTemplates(texts map[string]locales.Texts) (map[string]*template.Template, error) {
	result := make(map[string]*template.Template, len(texts))
	for lang, text := range texts {
		parsed, err := template.New("body").Funcs(template.FuncMap{
			"t":           text.String,
			"list":        text.List,
			"link":        func(target string) string { return localize(lang, target) },
			"productPath": productPath,
			"groups":      func() []productGroup { return productGroups },
			"featured":    func() []string { return featured },
			"ownApps":     func() []string { return ownApps },
			"isProduct":   func(name string) bool { return productPages[name] != "" },
		}).Parse(bodySource)
		if err != nil {
			return nil, err
		}
		result[lang] = parsed
	}
	return result, nil
}

func (p *pages) body(view pageView) (string, error) {
	data := bodyData{Name: view.route.name, Site: view.site, Posts: view.posts, Post: view.post}
	if view.post != nil {
		data.PostHTML = template.HTML(view.post.HTML)
	}
	var out strings.Builder
	err := p.bodies[view.route.lang].Execute(&out, data)
	return out.String(), err
}

func (p *pages) structuredData(view pageView, meta locales.Meta, canonical string) []any {
	type object = map[string]any
	text := p.texts[view.route.lang]
	lang := view.route.lang
	organization := object{
		"@type": "Organization", "@id": p.siteURL + "/#organization", "name": siteName, "url": p.siteURL + "/",
		"logo": p.siteURL + "/favicon-180.png", "email": contactEmail, "sameAs": []string{"https://github.com/Speedware"},
	}
	publisher := object{"@id": organization["@id"]}
	graph := []any{organization}
	crumbs := func(steps ...[2]string) object {
		items := []any{}
		for i, step := range append([][2]string{{siteName, "/"}}, steps...) {
			items = append(items, object{"@type": "ListItem", "position": i + 1, "name": step[0], "item": p.siteURL + localize(view.route.lang, step[1])})
		}
		return object{"@type": "BreadcrumbList", "itemListElement": items}
	}

	name := view.route.name
	switch {
	case name == routeHome:
		graph = append(graph, object{"@type": "WebSite", "name": siteName, "url": canonical, "inLanguage": lang, "publisher": publisher})
	case name == routePost:
		post := object{
			"@type": "BlogPosting", "headline": view.post.Title, "description": view.post.Excerpt, "inLanguage": locales.Default,
			"mainEntityOfPage": canonical, "author": publisher, "publisher": publisher, "image": p.siteURL + image(view),
			"dateModified": view.post.UpdatedAt,
		}
		if view.post.PublishedAt != nil {
			post["datePublished"] = view.post.PublishedAt
		}
		graph = append(graph, post, crumbs([2]string{text.String("nav", "blog"), "/blog"}, [2]string{view.post.Title, view.route.path}))
	case productPages[name] != "":
		graph = append(graph, object{
			"@type": "SoftwareApplication", "name": text.String("products", name, "name"), "description": meta.Description, "url": canonical,
			"applicationCategory": "BusinessApplication", "operatingSystem": productPages[name], "inLanguage": lang, "publisher": publisher,
		}, crumbs([2]string{text.String("nav", "products"), "/products"}, [2]string{text.String("products", name, "name"), view.route.path}))
	case name == "services":
		for _, id := range []struct{ name, text string }{{"development", "devText"}, {"printing", "printText"}} {
			graph = append(graph, object{
				"@type": "Service", "name": text.String("services", id.name, "name"), "description": text.String("servicesPage", id.text),
				"url": canonical + "#" + id.name, "provider": publisher,
			})
		}
		graph = append(graph, crumbs([2]string{text.String("nav", "services"), view.route.path}))
	default:
		graph = append(graph, crumbs([2]string{text.String("nav", name), view.route.path}))
	}
	return graph
}

func image(view pageView) string {
	if view.post != nil && view.post.Cover != "" {
		return view.post.Cover
	}
	return defaultImage
}

func jsonScript(graph []any) (string, error) {
	data, err := json.Marshal(map[string]any{"@context": "https://schema.org", "@graph": graph})
	return fmt.Sprintf(`<script type="application/ld+json">%s</script>`, data), err
}

func (s *Server) robots(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	fmt.Fprintf(w, "User-agent: *\nDisallow: /admin\nDisallow: /software/*/download\n\nSitemap: %s/sitemap.xml\n", s.cfg.SiteURL)
}

type sitemapLink struct {
	Rel  string `xml:"rel,attr"`
	Lang string `xml:"hreflang,attr"`
	Href string `xml:"href,attr"`
}

type sitemapURL struct {
	Loc     string        `xml:"loc"`
	LastMod string        `xml:"lastmod,omitempty"`
	Links   []sitemapLink `xml:"xhtml:link"`
}

type sitemap struct {
	XMLName xml.Name     `xml:"urlset"`
	NS      string       `xml:"xmlns,attr"`
	XHTML   string       `xml:"xmlns:xhtml,attr"`
	URLs    []sitemapURL `xml:"url"`
}

func (s *Server) sitemap(w http.ResponseWriter, r *http.Request) error {
	posts, err := s.store.Posts(r.Context(), true)
	if err != nil {
		return err
	}
	result := sitemap{NS: "http://www.sitemaps.org/schemas/sitemap/0.9", XHTML: "http://www.w3.org/1999/xhtml"}
	for _, target := range sortedRoutes() {
		langs := routeLangs(staticRoutes[target])
		links := []sitemapLink{}
		for _, alternate := range alternates(langs) {
			links = append(links, sitemapLink{"alternate", alternate.code, s.cfg.SiteURL + localize(alternate.lang, target)})
		}
		for _, lang := range langs {
			result.URLs = append(result.URLs, sitemapURL{Loc: s.cfg.SiteURL + localize(lang, target), Links: links})
		}
	}
	for _, post := range posts {
		result.URLs = append(result.URLs, sitemapURL{Loc: s.cfg.SiteURL + "/blog/" + post.Slug, LastMod: post.UpdatedAt.UTC().Format(time.RFC3339)})
	}
	w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	if _, err := w.Write([]byte(xml.Header)); err != nil {
		return err
	}
	return xml.NewEncoder(w).Encode(result)
}

func sortedRoutes() []string {
	targets := make([]string, 0, len(staticRoutes))
	for target := range staticRoutes {
		targets = append(targets, target)
	}
	slices.Sort(targets)
	return targets
}

func routeLangs(name string) []string {
	if name == routeBlog || name == routePost {
		return []string{locales.Default}
	}
	return locales.Langs
}

type alternate struct{ code, lang string }

func alternates(langs []string) []alternate {
	if len(langs) < 2 {
		return nil
	}
	result := []alternate{{"x-default", locales.Default}}
	for _, lang := range langs {
		result = append(result, alternate{lang, lang})
	}
	return result
}
