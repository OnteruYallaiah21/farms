package storage

import (
	"context"
	"fmt"
	"io"
)

// S3Store is reserved for object storage. Local storage is the current provider.
type S3Store struct {
	bucket string
}

func NewS3Store(bucket string) (*S3Store, error) {
	if bucket == "" {
		return nil, fmt.Errorf("s3 bucket is required")
	}
	return &S3Store{bucket: bucket}, nil
}

func (s *S3Store) Put(context.Context, string, io.Reader, string, int64) error {
	return fmt.Errorf("s3 storage is not enabled")
}

func (s *S3Store) Get(context.Context, string) (Object, error) {
	return Object{}, fmt.Errorf("s3 storage is not enabled")
}

func (s *S3Store) Delete(context.Context, string) error {
	return fmt.Errorf("s3 storage is not enabled")
}
