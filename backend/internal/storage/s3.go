package storage

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

// S3Store keeps files as objects in one bucket of an S3-compatible
// server (RustFS in the compose stacks), via the minio-go S3 client
// library. The bucket is created on construction so a fresh server is
// usable immediately; start-up fails fast when the server or the
// credentials are wrong.
type S3Store struct {
	client *minio.Client
	bucket string
}

// NewS3Store connects to endpoint (host:port) and returns a store on
// bucket, creating the bucket when it does not exist yet.
func NewS3Store(endpoint, accessKey, secretKey, bucket string, useSSL bool) (*S3Store, error) {
	if endpoint == "" {
		return nil, errors.New("storage: s3 endpoint is required")
	}
	if accessKey == "" || secretKey == "" {
		return nil, errors.New("storage: s3 access key and secret key are required")
	}
	if bucket == "" {
		return nil, errors.New("storage: s3 bucket is required")
	}
	client, err := minio.New(endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(accessKey, secretKey, ""),
		Secure: useSSL,
		// Pin the region so the client never issues extra
		// get-bucket-location round trips; RustFS defaults to us-east-1.
		Region: "us-east-1",
	})
	if err != nil {
		return nil, err
	}
	s := &S3Store{client: client, bucket: bucket}
	ctx := context.Background()
	exists, err := client.BucketExists(ctx, bucket)
	if err != nil {
		return nil, err
	}
	if !exists {
		if err := client.MakeBucket(ctx, bucket, minio.MakeBucketOptions{}); err != nil {
			// Two instances may race to create the bucket; treat an
			// already-taken name as success.
			if exists, checkErr := client.BucketExists(ctx, bucket); checkErr != nil || !exists {
				return nil, err
			}
		}
	}
	return s, nil
}

func (s *S3Store) Put(ctx context.Context, key, contentType string, data []byte) error {
	_, err := s.client.PutObject(ctx, s.bucket, key, bytes.NewReader(data), int64(len(data)), minio.PutObjectOptions{
		ContentType: contentType,
	})
	return err
}

func (s *S3Store) Open(ctx context.Context, key string) (io.ReadCloser, error) {
	if key == "" {
		return nil, ErrNotFound
	}
	// GetObject is lazy: the S3 status only surfaces on the first read.
	// Stat it here so a missing key fails as ErrNotFound before the
	// handler has committed a 200.
	obj, err := s.client.GetObject(ctx, s.bucket, key, minio.GetObjectOptions{})
	if err != nil {
		return nil, mapS3Error(err)
	}
	if _, err := obj.Stat(); err != nil {
		_ = obj.Close()
		return nil, mapS3Error(err)
	}
	return obj, nil
}

func (s *S3Store) Delete(ctx context.Context, key string) error {
	if key == "" {
		return nil
	}
	// S3 deletes of missing keys succeed, which is the compensation
	// behavior the submit flow relies on.
	return s.client.RemoveObject(ctx, s.bucket, key, minio.RemoveObjectOptions{})
}

// mapS3Error turns S3 "no such object" responses into ErrNotFound and
// leaves every other error intact for the 500 path.
func mapS3Error(err error) error {
	if err == nil {
		return nil
	}
	resp := minio.ToErrorResponse(err)
	if resp.StatusCode == http.StatusNotFound || resp.Code == minio.NoSuchKey {
		return ErrNotFound
	}
	return err
}
