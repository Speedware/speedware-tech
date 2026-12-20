package locales

import (
	"embed"
	"encoding/json"
	"fmt"
	"slices"
)

//go:embed *.json
var files embed.FS

const Default = "ru"

var Langs = []string{"ru", "en", "de", "it"}

type Meta struct {
	Title       string
	Description string
}

type Texts map[string]any

func (t Texts) find(keys []string) any {
	var node any = map[string]any(t)
	for _, key := range keys {
		branch, ok := node.(map[string]any)
		if !ok {
			return nil
		}
		node = branch[key]
	}
	return node
}

func (t Texts) String(keys ...string) string {
	value, _ := t.find(keys).(string)
	return value
}

func (t Texts) List(keys ...string) []any {
	value, _ := t.find(keys).([]any)
	return value
}

func (t Texts) Meta(route string) Meta {
	return Meta{Title: t.String("meta", route, "title"), Description: t.String("meta", route, "description")}
}

func Load() (map[string]Texts, error) {
	result := make(map[string]Texts, len(Langs))
	for _, lang := range Langs {
		raw, err := files.ReadFile(lang + ".json")
		if err != nil {
			return nil, err
		}
		var locale Texts
		if err := json.Unmarshal(raw, &locale); err != nil {
			return nil, fmt.Errorf("%s.json: %w", lang, err)
		}
		result[lang] = locale
	}
	return result, nil
}

func Valid(lang string) bool { return slices.Contains(Langs, lang) }
