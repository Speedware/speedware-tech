package content

import (
	"fmt"
	"slices"
	"strings"
	"unicode"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

const keepPrefix = "keep-"

func parseFragment(source string) ([]*html.Node, error) {
	return html.ParseFragment(strings.NewReader(source), &html.Node{Type: html.ElementNode, Data: "body", DataAtom: atom.Body})
}

func renderNode(node *html.Node) (string, error) {
	var out strings.Builder
	err := html.Render(&out, node)
	return out.String(), err
}

func attribute(node *html.Node, name string) string {
	for _, attr := range node.Attr {
		if attr.Key == name {
			return attr.Val
		}
	}
	return ""
}

func nodeText(node *html.Node) string {
	var out strings.Builder
	for child := range node.Descendants() {
		if child.Type == html.TextNode {
			out.WriteString(child.Data)
		}
	}
	return out.String()
}

func isCode(node *html.Node) bool {
	return node.Type == html.ElementNode && (node.DataAtom == atom.Code || node.DataAtom == atom.Pre)
}

func codeNodes(node *html.Node) []*html.Node {
	if isCode(node) {
		return []*html.Node{node}
	}
	var found []*html.Node
	for child := range node.ChildNodes() {
		found = append(found, codeNodes(child)...)
	}
	return found
}

func HasRussian(text string) bool {
	return strings.ContainsFunc(text, func(r rune) bool { return unicode.Is(unicode.Cyrillic, r) })
}

func parseBlock(block string) *html.Node {
	nodes, err := parseFragment(block)
	if err != nil || len(nodes) != 1 || nodes[0].Type != html.ElementNode {
		return nil
	}
	return nodes[0]
}

func Translatable(block string) bool {
	root := parseBlock(block)
	if root == nil || isCode(root) {
		return false
	}
	for _, node := range codeNodes(root) {
		node.Parent.RemoveChild(node)
	}
	return HasRussian(nodeText(root))
}

func MarkCode(block string) string {
	root := parseBlock(block)
	for i, node := range codeNodes(root) {
		node.Attr = append(node.Attr, html.Attribute{Key: "id", Val: fmt.Sprint(keepPrefix, i)})
	}
	marked, _ := renderNode(root)
	return marked
}

func RestoreCode(block, translated string) (string, bool) {
	original, result := parseBlock(block), parseBlock(translated)
	if original == nil || result == nil || original.Data != result.Data {
		return "", false
	}
	originals, copies := codeNodes(original), codeNodes(result)
	if len(originals) != len(copies) {
		return "", false
	}
	slots := make([]string, 0, len(copies))
	for _, node := range copies {
		slots = append(slots, attribute(node, "id"))
	}
	for i, source := range originals {
		slot := slices.Index(slots, fmt.Sprint(keepPrefix, i))
		if slot < 0 {
			return "", false
		}
		place := copies[slot]
		source.Parent.RemoveChild(source)
		place.Parent.InsertBefore(source, place)
		place.Parent.RemoveChild(place)
	}
	result.Attr = original.Attr
	restored, err := renderNode(result)
	if err != nil {
		return "", false
	}
	return policy.Sanitize(restored), true
}
