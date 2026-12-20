package store

import (
	"context"
	_ "embed"

	"github.com/jackc/pgx/v5"
)

//go:embed seed/rustdesk.md
var rustdeskBody string

func seedRustdesk(ctx context.Context, tx pgx.Tx) error {
	_, err := tx.Exec(ctx, `INSERT INTO posts (slug, title, excerpt, body, cover, published, published_at)
		VALUES ('rustdesk-server', 'Поднимаем Rustdesk сервер',
			'Свой сервер для удалённого доступа: Docker Compose, порты, ключ шифрования и настройка клиентов.',
			$1, '/image/blog/rustdesk-server.jpg', true, now())`, rustdeskBody)
	return err
}
