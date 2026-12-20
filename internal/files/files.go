package files

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
)

const MaxImageBytes = 15 << 20

var (
	ErrTooLarge = errors.New("file too large")
	ErrBadImage = errors.New("unsupported image")

	imageExt = map[string]string{"image/png": ".png", "image/jpeg": ".jpg", "image/webp": ".webp", "image/gif": ".gif"}
)

type Storage struct {
	files  string
	images string
}

func New(dataDir string) (*Storage, error) {
	s := &Storage{files: filepath.Join(dataDir, "files"), images: filepath.Join(dataDir, "images")}
	for _, dir := range []string{s.files, s.images} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, err
		}
	}
	return s, nil
}

func (s *Storage) ImagesDir() string { return s.images }

func (s *Storage) Open(key string) (*os.File, error) {
	return os.Open(filepath.Join(s.files, filepath.Base(key)))
}

func (s *Storage) Save(src io.Reader, limit int64) (string, int64, error) {
	key := randomName()
	size, err := write(filepath.Join(s.files, key), src, limit)
	return key, size, err
}

func (s *Storage) SaveImage(src io.Reader) (string, error) {
	head := make([]byte, 512)
	n, err := io.ReadFull(src, head)
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) {
		return "", ErrBadImage
	}
	ext, ok := imageExt[http.DetectContentType(head[:n])]
	if !ok {
		return "", ErrBadImage
	}
	name := randomName() + ext
	_, err = write(filepath.Join(s.images, name), io.MultiReader(bytes.NewReader(head[:n]), src), MaxImageBytes)
	return name, err
}

func (s *Storage) Remove(key string) error {
	if key == "" {
		return nil
	}
	err := os.Remove(filepath.Join(s.files, filepath.Base(key)))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}

func write(path string, src io.Reader, limit int64) (size int64, err error) {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		return 0, err
	}
	defer func() {
		if closeErr := file.Close(); err == nil {
			err = closeErr
		}
		if err != nil {
			os.Remove(path)
		}
	}()
	size, err = io.Copy(file, io.LimitReader(src, limit+1))
	if err == nil && size > limit {
		err = ErrTooLarge
	}
	return size, err
}

func randomName() string {
	raw := make([]byte, 16)
	rand.Read(raw)
	return hex.EncodeToString(raw)
}
