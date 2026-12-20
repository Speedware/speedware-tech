package web

import (
	"net/http"
	"slices"
	"time"
	"unicode/utf8"

	"github.com/speedware/speedware-tech/internal/store"
)

const (
	messageLimit   = 5
	messageWindow  = 15 * time.Minute
	maxMessageText = 4000
	minContact     = 4
)

var messageTopics = []string{"", "development", "printing", "anyscreen", "fenestra"}

func (s *Server) sendMessage(w http.ResponseWriter, r *http.Request) error {
	var body struct{ Topic, Name, Contact, Text, Website string }
	if err := readJSON(w, r, &body); err != nil {
		return err
	}
	done := map[string]bool{"ok": true}
	if body.Website != "" {
		return writeJSON(w, http.StatusOK, done)
	}
	message := store.Message{
		Topic: body.Topic, Name: trim(body.Name, maxShortText), Contact: trim(body.Contact, maxShortText), Text: trim(body.Text, maxMessageText),
	}
	if !slices.Contains(messageTopics, message.Topic) || utf8.RuneCountInString(message.Contact) < minContact || message.Text == "" {
		return fail(unprocessable, "Укажите контакт и текст сообщения")
	}
	if !s.messages.Allow(s.clientIP(r)) {
		return fail(http.StatusTooManyRequests, "Слишком много сообщений. Повторите через 15 минут.")
	}
	if err := s.store.AddMessage(r.Context(), message); err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, done)
}

func (s *Server) adminMessages(w http.ResponseWriter, r *http.Request) error {
	messages, err := s.store.Messages(r.Context())
	if err != nil {
		return err
	}
	if messages == nil {
		messages = []store.Message{}
	}
	return writeJSON(w, http.StatusOK, messages)
}

func (s *Server) markMessage(w http.ResponseWriter, r *http.Request) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	var body struct{ Seen bool }
	if err := readJSON(w, r, &body); err != nil {
		return err
	}
	if err := s.store.MarkMessage(r.Context(), id, body.Seen); err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) deleteMessage(w http.ResponseWriter, r *http.Request) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	if err := s.store.DeleteMessage(r.Context(), id); err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}
