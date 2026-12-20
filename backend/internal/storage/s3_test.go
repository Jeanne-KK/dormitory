package storage

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// fakeS3 implements just enough of the S3 REST surface for the store
// tests: bucket existence (HEAD), bucket creation (PUT on the bucket),
// object upload (PUT), object download (GET), and removal (DELETE).
// It never validates signatures; it exists to pin our error mapping,
// not to test RustFS itself.
type fakeS3 struct {
	mu       sync.Mutex
	buckets  map[string]bool
	objects  map[string]fakeObject
	requests []string
}

type fakeObject struct {
	data        []byte
	contentType string
}

func newFakeS3() *fakeS3 {
	return &fakeS3{buckets: map[string]bool{}, objects: map[string]fakeObject{}}
}

func (f *fakeS3) handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()

		path := strings.TrimPrefix(r.URL.Path, "/")
		bucket, key := path, ""
		if i := strings.Index(path, "/"); i >= 0 {
			bucket, key = path[:i], path[i+1:]
		}
		f.requests = append(f.requests, r.Method+" "+path)

		switch {
		case r.Method == http.MethodHead && key == "":
			if f.buckets[bucket] {
				w.WriteHeader(http.StatusOK)
			} else {
				w.WriteHeader(http.StatusNotFound)
			}
		case r.Method == http.MethodHead:
			// Object.Stat() issues a HEAD before the first read.
			obj, ok := f.objects[path]
			if !ok {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			setObjectHeaders(w, obj)
			w.WriteHeader(http.StatusOK)
		case r.Method == http.MethodPut && key == "":
			f.buckets[bucket] = true
			w.WriteHeader(http.StatusOK)
		case r.Method == http.MethodPut:
			data, _ := io.ReadAll(r.Body)
			// Streaming-signed uploads arrive as aws-chunked framing;
			// real S3 stores the decoded payload, so the fake must too.
			if r.Header.Get("Content-Encoding") == "aws-chunked" ||
				r.Header.Get("X-Amz-Content-Sha256") == "STREAMING-AWS4-HMAC-SHA256-PAYLOAD" {
				data = decodeAWSChunked(data)
			}
			f.objects[path] = fakeObject{data: data, contentType: r.Header.Get("Content-Type")}
			w.Header().Set("ETag", "\"d41d8cd98f00b204e9800998ecf8427e\"")
			w.WriteHeader(http.StatusOK)
		case r.Method == http.MethodGet && key != "":
			obj, ok := f.objects[path]
			if !ok {
				writeS3Error(w, http.StatusNotFound, "NoSuchKey")
				return
			}
			setObjectHeaders(w, obj)
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write(obj.data)
		case r.Method == http.MethodDelete:
			delete(f.objects, path)
			w.WriteHeader(http.StatusNoContent)
		default:
			writeS3Error(w, http.StatusBadRequest, "InvalidRequest")
		}
	})
}

func writeS3Error(w http.ResponseWriter, status int, code string) {
	w.Header().Set("Content-Type", "application/xml")
	w.WriteHeader(status)
	fmt.Fprintf(w, `<?xml version="1.0" encoding="UTF-8"?><Error><Code>%s</Code><Message>fake s3 error</Message></Error>`, code)
}

// setObjectHeaders carries the headers StatObject and GetObject parse.
func setObjectHeaders(w http.ResponseWriter, obj fakeObject) {
	w.Header().Set("Content-Type", obj.contentType)
	w.Header().Set("Content-Length", fmt.Sprint(len(obj.data)))
	w.Header().Set("ETag", "\"d41d8cd98f00b204e9800998ecf8427e\"")
	w.Header().Set("Last-Modified", time.Now().UTC().Format(http.TimeFormat))
}

// decodeAWSChunked strips "<hex>[;chunk-signature=..]\r\n<data>\r\n"
// framing down to the concatenated chunk payloads.
func decodeAWSChunked(body []byte) []byte {
	out := make([]byte, 0, len(body))
	for {
		nl := bytes.Index(body, []byte("\r\n"))
		if nl < 0 {
			break
		}
		header := string(body[:nl])
		if semi := strings.IndexByte(header, ';'); semi >= 0 {
			header = header[:semi]
		}
		size, err := strconv.ParseInt(header, 16, 64)
		if err != nil || size == 0 {
			break
		}
		if int(size) > len(body[nl+2:]) {
			break
		}
		body = body[nl+2:]
		out = append(out, body[:size]...)
		body = body[size:]
	}
	return out
}

func newTestS3Store(t *testing.T) (*S3Store, *fakeS3) {
	t.Helper()
	f := newFakeS3()
	srv := httptest.NewServer(f.handler())
	t.Cleanup(srv.Close)
	store, err := NewS3Store(strings.TrimPrefix(srv.URL, "http://"), "access", "secret", "dormitory", false)
	if err != nil {
		t.Fatalf("new s3 store: %v", err)
	}
	return store, f
}

func TestS3StoreCreatesBucketAndRoundTrips(t *testing.T) {
	t.Parallel()
	s, f := newTestS3Store(t)
	ctx := context.Background()

	if !f.buckets["dormitory"] {
		t.Fatal("the bucket should be created at construction")
	}

	data := []byte("slip-bytes")
	if err := s.Put(ctx, "cafebabe.jpg", "image/jpeg", data); err != nil {
		t.Fatalf("put: %v", err)
	}
	rc, err := s.Open(ctx, "cafebabe.jpg")
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	got, err := io.ReadAll(rc)
	_ = rc.Close()
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if !bytes.Equal(got, data) {
		t.Fatalf("content: %q", got)
	}

	if err := s.Delete(ctx, "cafebabe.jpg"); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if err := s.Delete(ctx, "cafebabe.jpg"); err != nil {
		t.Fatalf("delete missing should be idempotent: %v", err)
	}
	if _, err := s.Open(ctx, "cafebabe.jpg"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("open missing: %v", err)
	}
}

// Open must surface a missing object as ErrNotFound before any read,
// so the handler can answer 404 instead of 200-then-truncated.
func TestS3StoreOpenMissingObjectIsNotFound(t *testing.T) {
	t.Parallel()
	s, _ := newTestS3Store(t)

	if _, err := s.Open(context.Background(), "missing.png"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("open missing: %v", err)
	}
	if _, err := s.Open(context.Background(), ""); !errors.Is(err, ErrNotFound) {
		t.Fatalf("open empty key: %v", err)
	}
}

func TestS3StoreConfigValidation(t *testing.T) {
	t.Parallel()
	invalid := []struct {
		name                             string
		endpoint, access, secret, bucket string
	}{
		{"no endpoint", "", "a", "b", "bucket"},
		{"no access key", "127.0.0.1:9000", "", "b", "bucket"},
		{"no secret key", "127.0.0.1:9000", "a", "", "bucket"},
		{"no bucket", "127.0.0.1:9000", "a", "b", ""},
	}
	for _, tc := range invalid {
		if _, err := NewS3Store(tc.endpoint, tc.access, tc.secret, tc.bucket, false); err == nil {
			t.Fatalf("%s: expected an error", tc.name)
		}
	}
}
