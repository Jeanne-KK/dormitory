package storage

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// LocalStore keeps files inside one directory, the local-disk fallback
// used when no S3 endpoint is configured. It is also the store used by
// unit tests, which is why it carries the path-escape guard the handler
// used to perform.
type LocalStore struct {
	dir string
}

// NewLocalStore returns a store rooted at dir. The directory is created
// lazily by Put, matching the previous upload behavior.
func NewLocalStore(dir string) *LocalStore {
	return &LocalStore{dir: filepath.Clean(dir)}
}

func (s *LocalStore) Put(_ context.Context, key, contentType string, data []byte) error {
	full, err := s.resolve(key)
	if err != nil {
		return err
	}
	_ = contentType // the extension on disk carries the type
	if err := os.MkdirAll(s.dir, 0o755); err != nil {
		return err
	}
	return os.WriteFile(full, data, 0o644)
}

func (s *LocalStore) Open(_ context.Context, key string) (io.ReadCloser, error) {
	full, err := s.resolve(key)
	if err != nil {
		return nil, err
	}
	f, err := os.Open(full)
	if os.IsNotExist(err) {
		return nil, ErrNotFound
	}
	return f, err
}

func (s *LocalStore) Delete(_ context.Context, key string) error {
	full, err := s.resolve(key)
	if err != nil {
		return err
	}
	if err := os.Remove(full); os.IsNotExist(err) {
		return nil
	}
	return err
}

// resolve maps a key to a path below the store directory. A tampered
// database row must never reach outside it, so anything that escapes
// after cleaning resolves to ErrNotFound instead.
func (s *LocalStore) resolve(key string) (string, error) {
	if key == "" {
		return "", ErrNotFound
	}
	cleaned := filepath.Clean(key)
	if cleaned == "." || cleaned == ".." || strings.HasPrefix(cleaned, "..") {
		return "", ErrNotFound
	}
	full := filepath.Join(s.dir, cleaned)
	if full == s.dir || !strings.HasPrefix(full, s.dir+string(os.PathSeparator)) {
		return "", ErrNotFound
	}
	return full, nil
}
