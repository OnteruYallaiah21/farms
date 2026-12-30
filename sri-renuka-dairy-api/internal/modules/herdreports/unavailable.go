package herdreports

import (
	"context"
	"fmt"
	"io"

	"sri-renuka-dairy-api/internal/platform/storage"
)

type unavailableStore struct{}

func (unavailableStore) Put(context.Context, string, io.Reader, string, int64) error {
	return fmt.Errorf("file storage is unavailable")
}

func (unavailableStore) Get(context.Context, string) (storage.Object, error) {
	return storage.Object{}, fmt.Errorf("file storage is unavailable")
}

func (unavailableStore) Delete(context.Context, string) error {
	return fmt.Errorf("file storage is unavailable")
}
