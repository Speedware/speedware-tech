package translate

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

const (
	maxResponse    = 1 << 20
	requestTimeout = 5 * time.Minute
)

var (
	errUnavailable = errors.New("переводчик не отвечает: после установки он несколько минут скачивает языки")
	errIncomplete  = errors.New("переводчик прислал неполный ответ")
)

type client struct {
	url  string
	http http.Client
}

func (c *client) translate(ctx context.Context, lang, format string, texts []string) ([]string, error) {
	payload, err := json.Marshal(map[string]any{"source": "ru", "target": lang, "format": format, "q": texts})
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.url+"/translate", bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := c.http.Do(req)
	if err != nil {
		return nil, errUnavailable
	}
	defer res.Body.Close()
	body, err := io.ReadAll(io.LimitReader(res.Body, maxResponse))
	if err != nil {
		return nil, errUnavailable
	}
	var result struct {
		Error          string
		TranslatedText []string
	}
	if res.StatusCode != http.StatusOK {
		json.Unmarshal(body, &result)
		return nil, fmt.Errorf("переводчик ответил ошибкой %d: %s", res.StatusCode, result.Error)
	}
	if err := json.Unmarshal(body, &result); err != nil || len(result.TranslatedText) != len(texts) {
		return nil, errIncomplete
	}
	return result.TranslatedText, nil
}
