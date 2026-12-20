package storage

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestLocalStoreRoundTrip(t *testing.T) {
	t.Parallel()

	// The directory itself does not exist yet; Put must create it.
	dir := filepath.Join(t.TempDir(), "nested", "uploads")
	s := NewLocalStore(dir)
	ctx := context.Background()

	if err := s.Put(ctx, "deadbeef.png", "image/png", []byte("slip-bytes")); err != nil {
		t.Fatalf("put: %v", err)
	}
	rc, err := s.Open(ctx, "deadbeef.png")
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	got, err := io.ReadAll(rc)
	_ = rc.Close()
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if !bytes.Equal(got, []byte("slip-bytes")) {
		t.Fatalf("content: %q", got)
	}

	if err := s.Delete(ctx, "deadbeef.png"); err != nil {
		t.Fatalf("delete: %v", err)
	}
	// Deleting a missing key is not an error so it can be used as
	// compensation after a partial submit.
	if err := s.Delete(ctx, "deadbeef.png"); err != nil {
		t.Fatalf("delete missing: %v", err)
	}
	if _, err := s.Open(ctx, "deadbeef.png"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("open missing: %v", err)
	}
}

func TestLocalStoreMissingKeyIsNotFound(t *testing.T) {
	t.Parallel()
	s := NewLocalStore(t.TempDir())
	if _, err := s.Open(context.Background(), "gone.png"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("open missing: %v", err)
	}
}

// A tampered database row must never resolve outside the store
// directory, on read or write.
func TestLocalStoreCannotEscapeDir(t *testing.T) {
	t.Parallel()
	base := t.TempDir()
	dir := filepath.Join(base, "uploads")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(base, "secret.txt"), []byte("secret"), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
	s := NewLocalStore(dir)

	for _, key := range []string{"", ".", "..", "../secret.txt", "sub/../../secret.txt"} {
		if _, err := s.Open(context.Background(), key); !errors.Is(err, ErrNotFound) {
			t.Fatalf("open %q: %v", key, err)
		}
		if err := s.Put(context.Background(), key, "image/png", []byte("x")); !errors.Is(err, ErrNotFound) {
			t.Fatalf("put %q: %v", key, err)
		}
		if _, err := os.Stat(filepath.Join(base, "secret.txt")); err != nil {
			t.Fatalf("secret vanished after %q: %v", key, err)
		}
	}
}
