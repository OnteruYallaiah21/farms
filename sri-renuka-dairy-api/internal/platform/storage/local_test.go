package storage

import (
	"context"
	"strings"
	"testing"
)

func TestLocalStore_RejectsPathTraversal(t *testing.T) {
	store, err := NewLocalStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Put(context.Background(), "../secret.txt", strings.NewReader("nope"), "text/plain", 4); err == nil {
		t.Fatal("expected path traversal to fail")
	}
}

func TestLocalStore_PutGetDelete(t *testing.T) {
	store, err := NewLocalStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Put(context.Background(), "receipts/a.txt", strings.NewReader("ok"), "text/plain", 2); err != nil {
		t.Fatal(err)
	}
	obj, err := store.Get(context.Background(), "receipts/a.txt")
	if err != nil {
		t.Fatal(err)
	}
	obj.Body.Close()
	if err := store.Delete(context.Background(), "receipts/a.txt"); err != nil {
		t.Fatal(err)
	}
}
