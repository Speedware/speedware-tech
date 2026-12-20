package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/argon2"
)

const (
	SessionTTL  = 14 * 24 * time.Hour
	maxFailures = 5
	window      = 15 * time.Minute
)

var (
	ErrInvalid = errors.New("invalid credentials")
	ErrBlocked = errors.New("too many attempts")
)

type Admin struct {
	ID           int
	Login        string
	PasswordHash string
}

type failure struct {
	count int
	until time.Time
}

type Service struct {
	pool      *pgxpool.Pool
	hashing   chan struct{}
	dummyHash string
	mu        sync.Mutex
	failures  map[string]failure
}

func New(pool *pgxpool.Pool) *Service {
	s := &Service{pool: pool, hashing: make(chan struct{}, 4), failures: map[string]failure{}}
	s.dummyHash = s.hash(rand.Text())
	return s
}

func (s *Service) derive(password string, salt []byte) []byte {
	s.hashing <- struct{}{}
	defer func() { <-s.hashing }()
	return argon2.IDKey([]byte(password), salt, 2, 19*1024, 1, 32)
}

func (s *Service) hash(password string) string {
	salt := make([]byte, 16)
	rand.Read(salt)
	return hex.EncodeToString(salt) + ":" + hex.EncodeToString(s.derive(password, salt))
}

func (s *Service) Verify(password, stored string) bool {
	saltHex, keyHex, _ := strings.Cut(stored, ":")
	salt, saltErr := hex.DecodeString(saltHex)
	key, keyErr := hex.DecodeString(keyHex)
	if saltErr != nil || keyErr != nil {
		return false
	}
	return subtle.ConstantTimeCompare(s.derive(password, salt), key) == 1
}

func (s *Service) EnsureAdmin(ctx context.Context, login, password string) (bool, error) {
	var exists bool
	if err := s.pool.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM admins)").Scan(&exists); err != nil || exists {
		return exists, err
	}
	if login == "" || password == "" {
		return false, nil
	}
	_, err := s.pool.Exec(ctx, "INSERT INTO admins (login, password_hash) VALUES ($1, $2)", login, s.hash(password))
	return err == nil, err
}

func (s *Service) Login(ctx context.Context, ip, login, password string) (string, error) {
	if !s.attempt(ip) {
		return "", ErrBlocked
	}
	var admin Admin
	err := s.pool.QueryRow(ctx, "SELECT id, login, password_hash FROM admins WHERE login = $1", login).Scan(&admin.ID, &admin.Login, &admin.PasswordHash)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return "", err
	}
	if admin.ID == 0 {
		s.Verify(password, s.dummyHash)
		return "", ErrInvalid
	}
	if !s.Verify(password, admin.PasswordHash) {
		return "", ErrInvalid
	}
	s.mu.Lock()
	delete(s.failures, ip)
	s.mu.Unlock()
	return s.startSession(ctx, admin.ID)
}

func (s *Service) attempt(ip string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	for key, entry := range s.failures {
		if now.After(entry.until) {
			delete(s.failures, key)
		}
	}
	entry, ok := s.failures[ip]
	if !ok {
		entry.until = now.Add(window)
	}
	if entry.count >= maxFailures {
		return false
	}
	entry.count++
	s.failures[ip] = entry
	return true
}

func (s *Service) startSession(ctx context.Context, adminID int) (string, error) {
	raw := make([]byte, 32)
	rand.Read(raw)
	token := hex.EncodeToString(raw)
	if _, err := s.pool.Exec(ctx, "DELETE FROM sessions WHERE expires_at <= now()"); err != nil {
		return "", err
	}
	_, err := s.pool.Exec(ctx, "INSERT INTO sessions (token_hash, admin_id, expires_at) VALUES ($1, $2, $3)", hashToken(token), adminID, time.Now().Add(SessionTTL))
	return token, err
}

func (s *Service) Current(ctx context.Context, token string) (*Admin, error) {
	if token == "" {
		return nil, nil
	}
	var admin Admin
	err := s.pool.QueryRow(ctx, `SELECT admins.id, admins.login, admins.password_hash FROM sessions
		JOIN admins ON admins.id = sessions.admin_id
		WHERE token_hash = $1 AND expires_at > now()`, hashToken(token)).Scan(&admin.ID, &admin.Login, &admin.PasswordHash)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &admin, nil
}

func (s *Service) Logout(ctx context.Context, token string) error {
	_, err := s.pool.Exec(ctx, "DELETE FROM sessions WHERE token_hash = $1", hashToken(token))
	return err
}

func (s *Service) ChangePassword(ctx context.Context, adminID int, password string) (string, error) {
	if _, err := s.pool.Exec(ctx, "UPDATE admins SET password_hash = $1 WHERE id = $2", s.hash(password), adminID); err != nil {
		return "", err
	}
	if _, err := s.pool.Exec(ctx, "DELETE FROM sessions WHERE admin_id = $1", adminID); err != nil {
		return "", err
	}
	return s.startSession(ctx, adminID)
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
