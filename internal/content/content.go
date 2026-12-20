package content

import (
	"bytes"
	"fmt"
	"regexp"
	"strings"

	"github.com/microcosm-cc/bluemonday"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer/html"
)

const (
	maxSlug        = 80
	wordsPerMinute = 180
)

var translit = strings.NewReplacer(
	"а", "a", "б", "b", "в", "v", "г", "g", "д", "d", "е", "e", "ё", "e", "ж", "zh", "з", "z", "и", "i", "й", "y",
	"к", "k", "л", "l", "м", "m", "н", "n", "о", "o", "п", "p", "р", "r", "с", "s", "т", "t", "у", "u", "ф", "f",
	"х", "h", "ц", "ts", "ч", "ch", "ш", "sh", "щ", "sch", "ъ", "", "ы", "y", "ь", "", "э", "e", "ю", "yu", "я", "ya",
)

var (
	nonSlug  = regexp.MustCompile(`[^a-z0-9]+`)
	markdown = goldmark.New(
		goldmark.WithExtensions(extension.GFM),
		goldmark.WithParserOptions(parser.WithAutoHeadingID()),
		goldmark.WithRendererOptions(html.WithUnsafe()),
	)
	policy = newPolicy()
)

type Heading struct {
	ID   string `json:"id"`
	Text string `json:"text"`
}

func newPolicy() *bluemonday.Policy {
	p := bluemonday.UGCPolicy()
	p.AllowAttrs("id").Matching(regexp.MustCompile(`^[a-z0-9-]+$`)).OnElements("h1", "h2", "h3", "h4")
	p.AllowAttrs("class").Matching(regexp.MustCompile(`^language-[\w+-]+$`)).OnElements("code")
	p.RequireNoFollowOnLinks(false)
	p.AddTargetBlankToFullyQualifiedLinks(true)
	return p
}

func Slugify(value string) string {
	slug := nonSlug.ReplaceAllString(translit.Replace(strings.ToLower(value)), "-")
	if len(slug) > maxSlug {
		slug = slug[:maxSlug]
	}
	return strings.Trim(slug, "-")
}

type headingIDs map[string]int

func (ids headingIDs) Generate(value []byte, _ ast.NodeKind) []byte {
	base := Slugify(string(value))
	if base == "" {
		base = "section"
	}
	ids[base]++
	if ids[base] > 1 {
		return fmt.Appendf(nil, "%s-%d", base, ids[base])
	}
	return []byte(base)
}

func (ids headingIDs) Put(value []byte) { ids[string(value)]++ }

func Blocks(source string) ([]string, error) {
	var out bytes.Buffer
	context := parser.NewContext(parser.WithIDs(headingIDs{}))
	if err := markdown.Convert([]byte(source), &out, parser.WithContext(context)); err != nil {
		return nil, err
	}
	nodes, err := parseFragment(policy.Sanitize(out.String()))
	if err != nil {
		return nil, err
	}
	blocks := []string{}
	for _, node := range nodes {
		block, err := renderNode(node)
		if err != nil {
			return nil, err
		}
		if strings.TrimSpace(block) != "" {
			blocks = append(blocks, block)
		}
	}
	return blocks, nil
}

func Assemble(blocks []string) (string, []Heading, error) {
	toc := []Heading{}
	for _, block := range blocks {
		if !strings.HasPrefix(block, "<h2") {
			continue
		}
		nodes, err := parseFragment(block)
		if err != nil {
			return "", nil, err
		}
		toc = append(toc, Heading{ID: attribute(nodes[0], "id"), Text: nodeText(nodes[0])})
	}
	page := strings.NewReplacer("<table>", `<div class="table-wrap"><table>`, "</table>", "</table></div>").Replace(strings.Join(blocks, "\n"))
	return page, toc, nil
}

func Render(source string) (string, []Heading, error) {
	blocks, err := Blocks(source)
	if err != nil {
		return "", nil, err
	}
	return Assemble(blocks)
}

func ReadingMinutes(source string) int {
	return max(1, (len(strings.Fields(source))+wordsPerMinute/2)/wordsPerMinute)
}
