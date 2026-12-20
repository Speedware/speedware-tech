package store

import (
	"context"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"errors"
	"io/fs"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed migrations/*.sql
var migrations embed.FS

const migrationLock = 727301

var (
	ErrNotFound = errors.New("not found")
	ErrConflict = errors.New("conflict")
)

type Store struct {
	Pool *pgxpool.Pool
}

type Post struct {
	ID          int        `json:"id"`
	Slug        string     `json:"slug"`
	Title       string     `json:"title"`
	Excerpt     string     `json:"excerpt"`
	Body        string     `json:"body"`
	Cover       string     `json:"cover"`
	Published   bool       `json:"published"`
	PublishedAt *time.Time `json:"publishedAt"`
	UpdatedAt   time.Time  `json:"-"`
}

type Software struct {
	ID          int    `json:"id"`
	Category    string `json:"category"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Version     string `json:"version"`
	Platform    string `json:"platform"`
	URL         string `json:"url"`
	FileKey     string `json:"-"`
	FileName    string `json:"fileName"`
	FileSize    int64  `json:"fileSize"`
	Downloads   int    `json:"downloads"`
	Published   bool   `json:"published"`
}

type Category struct {
	ID   int    `json:"id"`
	Slug string `json:"slug"`
	Name string `json:"name"`
	Text string `json:"text"`
	Icon string `json:"icon"`
}

type Message struct {
	ID        int       `json:"id"`
	Topic     string    `json:"topic"`
	Name      string    `json:"name"`
	Contact   string    `json:"contact"`
	Text      string    `json:"text"`
	Seen      bool      `json:"seen"`
	CreatedAt time.Time `json:"createdAt"`
}

type Banner struct {
	Enabled  bool   `json:"enabled"`
	Color    string `json:"color"`
	LinkURL  string `json:"linkUrl"`
	Text     string `json:"text"`
	LinkText string `json:"linkText"`
}

func Open(ctx context.Context, url string) (*Store, error) {
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	return &Store{Pool: pool}, nil
}

func (s *Store) Migrate(ctx context.Context) error {
	conn, err := s.Pool.Acquire(ctx)
	if err != nil {
		return err
	}
	defer conn.Release()
	if _, err := conn.Exec(ctx, "SELECT pg_advisory_lock($1)", migrationLock); err != nil {
		return err
	}
	defer conn.Exec(context.WithoutCancel(ctx), "SELECT pg_advisory_unlock($1)", migrationLock)

	if _, err := conn.Exec(ctx, "CREATE TABLE IF NOT EXISTS migrations (name text PRIMARY KEY, applied_at timestamptz NOT NULL DEFAULT now())"); err != nil {
		return err
	}
	names, err := fs.Glob(migrations, "migrations/*.sql")
	if err != nil {
		return err
	}
	for _, name := range names {
		sql, err := migrations.ReadFile(name)
		if err != nil {
			return err
		}
		if err := apply(ctx, conn, name, func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, string(sql))
			return err
		}); err != nil {
			return err
		}
	}
	return apply(ctx, conn, "seed/rustdesk", func(tx pgx.Tx) error { return seedRustdesk(ctx, tx) })
}

func apply(ctx context.Context, conn *pgxpool.Conn, name string, run func(pgx.Tx) error) error {
	return pgx.BeginFunc(ctx, conn, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, "INSERT INTO migrations (name) VALUES ($1) ON CONFLICT DO NOTHING", name)
		if err != nil || tag.RowsAffected() == 0 {
			return err
		}
		return run(tx)
	})
}

const postColumns = "id, slug, title, excerpt, body, cover, published, published_at, updated_at"

func (s *Store) Posts(ctx context.Context, onlyPublished bool) ([]Post, error) {
	rows, _ := s.Pool.Query(ctx, "SELECT "+postColumns+" FROM posts WHERE published OR NOT $1 ORDER BY coalesce(published_at, created_at) DESC, id DESC", onlyPublished)
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Post])
}

func (s *Store) PostByID(ctx context.Context, id int) (Post, error) {
	rows, _ := s.Pool.Query(ctx, "SELECT "+postColumns+" FROM posts WHERE id = $1", id)
	return single[Post](rows)
}

func (s *Store) PostBySlug(ctx context.Context, slug string) (Post, error) {
	rows, _ := s.Pool.Query(ctx, "SELECT "+postColumns+" FROM posts WHERE slug = $1", slug)
	return single[Post](rows)
}

func (s *Store) SavePost(ctx context.Context, post Post) (Post, error) {
	args := []any{post.Slug, post.Title, post.Excerpt, post.Body, post.Cover, post.Published}
	query := `INSERT INTO posts (slug, title, excerpt, body, cover, published, published_at)
		VALUES ($1, $2, $3, $4, $5, $6, CASE WHEN $6 THEN now() END) RETURNING ` + postColumns
	if post.ID != 0 {
		query = `UPDATE posts SET slug = $1, title = $2, excerpt = $3, body = $4, cover = $5, published = $6, updated_at = now(),
			published_at = CASE WHEN $6 THEN coalesce(published_at, now()) ELSE published_at END
			WHERE id = $7 RETURNING ` + postColumns
		args = append(args, post.ID)
	}
	rows, _ := s.Pool.Query(ctx, query, args...)
	return single[Post](rows)
}

func (s *Store) DeletePost(ctx context.Context, id int) error {
	_, err := s.Pool.Exec(ctx, "DELETE FROM posts WHERE id = $1", id)
	return err
}

const softwareColumns = "id, category, name, description, version, platform, url, file_key, file_name, file_size, downloads, published"

func (s *Store) Software(ctx context.Context, onlyPublished bool) ([]Software, error) {
	rows, _ := s.Pool.Query(ctx, "SELECT "+softwareColumns+" FROM software WHERE published OR NOT $1 ORDER BY lower(name), id", onlyPublished)
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Software])
}

func (s *Store) SoftwareByID(ctx context.Context, id int) (Software, error) {
	rows, _ := s.Pool.Query(ctx, "SELECT "+softwareColumns+" FROM software WHERE id = $1", id)
	return single[Software](rows)
}

func (s *Store) SaveSoftware(ctx context.Context, item Software) (Software, error) {
	args := []any{item.Category, item.Name, item.Description, item.Version, item.Platform, item.URL, item.FileKey, item.FileName, item.FileSize, item.Published}
	query := `INSERT INTO software (category, name, description, version, platform, url, file_key, file_name, file_size, published)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10) RETURNING ` + softwareColumns
	if item.ID != 0 {
		query = `UPDATE software SET category = $1, name = $2, description = $3, version = $4, platform = $5, url = $6,
			file_key = $7, file_name = $8, file_size = $9, published = $10, updated_at = now()
			WHERE id = $11 RETURNING ` + softwareColumns
		args = append(args, item.ID)
	}
	rows, _ := s.Pool.Query(ctx, query, args...)
	return single[Software](rows)
}

func (s *Store) DeleteSoftware(ctx context.Context, id int) (Software, error) {
	rows, _ := s.Pool.Query(ctx, "DELETE FROM software WHERE id = $1 RETURNING "+softwareColumns, id)
	return single[Software](rows)
}

func (s *Store) CountDownload(ctx context.Context, id int) error {
	_, err := s.Pool.Exec(ctx, "UPDATE software SET downloads = downloads + 1 WHERE id = $1", id)
	return err
}

const categoryColumns = "id, slug, name, text, icon"

func (s *Store) Categories(ctx context.Context) ([]Category, error) {
	rows, _ := s.Pool.Query(ctx, "SELECT "+categoryColumns+" FROM categories ORDER BY id")
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Category])
}

func (s *Store) SaveCategory(ctx context.Context, item Category) (Category, error) {
	query, args := "INSERT INTO categories (slug, name, text, icon) VALUES ($1, $2, $3, $4) RETURNING "+categoryColumns, []any{item.Slug, item.Name, item.Text, item.Icon}
	if item.ID != 0 {
		query, args = "UPDATE categories SET name = $2, text = $3, icon = $4 WHERE id = $1 RETURNING "+categoryColumns, []any{item.ID, item.Name, item.Text, item.Icon}
	}
	rows, _ := s.Pool.Query(ctx, query, args...)
	return single[Category](rows)
}

func (s *Store) DeleteCategory(ctx context.Context, id int) error {
	tag, err := s.Pool.Exec(ctx, "DELETE FROM categories WHERE id = $1 AND slug NOT IN (SELECT category FROM software)", id)
	if err == nil && tag.RowsAffected() == 0 {
		return ErrConflict
	}
	return err
}

func (s *Store) AddMessage(ctx context.Context, item Message) error {
	_, err := s.Pool.Exec(ctx, "INSERT INTO messages (topic, name, contact, text) VALUES ($1, $2, $3, $4)", item.Topic, item.Name, item.Contact, item.Text)
	return err
}

func (s *Store) Messages(ctx context.Context) ([]Message, error) {
	rows, _ := s.Pool.Query(ctx, "SELECT id, topic, name, contact, text, seen, created_at FROM messages ORDER BY id DESC")
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Message])
}

func (s *Store) UnreadMessages(ctx context.Context) (int, error) {
	var count int
	err := s.Pool.QueryRow(ctx, "SELECT count(*) FROM messages WHERE NOT seen").Scan(&count)
	return count, err
}

func (s *Store) MarkMessage(ctx context.Context, id int, seen bool) error {
	_, err := s.Pool.Exec(ctx, "UPDATE messages SET seen = $2 WHERE id = $1", id, seen)
	return err
}

func (s *Store) DeleteMessage(ctx context.Context, id int) error {
	_, err := s.Pool.Exec(ctx, "DELETE FROM messages WHERE id = $1", id)
	return err
}

func (s *Store) Banner(ctx context.Context) (Banner, error) {
	banner := Banner{Color: "#6a43db"}
	err := s.Pool.QueryRow(ctx, "SELECT value FROM settings WHERE key = 'banner'").Scan(&banner)
	if errors.Is(err, pgx.ErrNoRows) {
		return banner, nil
	}
	return banner, err
}

func (s *Store) SaveBanner(ctx context.Context, banner Banner) error {
	_, err := s.Pool.Exec(ctx, `INSERT INTO settings (key, value) VALUES ('banner', $1)
		ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value`, banner)
	return err
}

func hash(source string) string {
	sum := sha256.Sum256([]byte(source))
	return hex.EncodeToString(sum[:])
}

func (s *Store) Translations(ctx context.Context, lang string, sources []string) (map[string]string, error) {
	byHash := make(map[string]string, len(sources))
	hashes := make([]string, 0, len(sources))
	for _, source := range sources {
		key := hash(source)
		byHash[key] = source
		hashes = append(hashes, key)
	}
	rows, _ := s.Pool.Query(ctx, "SELECT source_hash, text FROM translations WHERE lang = $1 AND source_hash = ANY($2)", lang, hashes)
	result := make(map[string]string, len(sources))
	var key, text string
	_, err := pgx.ForEachRow(rows, []any{&key, &text}, func() error {
		result[byHash[key]] = text
		return nil
	})
	return result, err
}

func (s *Store) SaveTranslations(ctx context.Context, lang string, texts map[string]string) error {
	batch := &pgx.Batch{}
	for source, text := range texts {
		batch.Queue(`INSERT INTO translations (lang, source_hash, text) VALUES ($1, $2, $3)
			ON CONFLICT (lang, source_hash) DO UPDATE SET text = EXCLUDED.text`, lang, hash(source), text)
	}
	return s.Pool.SendBatch(ctx, batch).Close()
}

func single[T any](rows pgx.Rows) (T, error) {
	value, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[T])
	var pgErr *pgconn.PgError
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return value, ErrNotFound
	case errors.As(err, &pgErr) && pgErr.Code == "23505":
		return value, ErrConflict
	}
	return value, err
}
