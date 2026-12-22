package storage

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestLocalStorePutGetDelete(t *testing.T) {
	dir := t.TempDir()
	store, err := NewLocalStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if _, err := store.Put(ctx, "1/demo.txt", []byte("hello"), "text/plain"); err != nil {
		t.Fatal(err)
	}
	data, obj, err := store.Get(ctx, "1/demo.txt")
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "hello" || obj.Size != 5 {
		t.Fatalf("got %q size %d", data, obj.Size)
	}
	if err := store.Delete(ctx, "1/demo.txt"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "1/demo.txt")); !os.IsNotExist(err) {
		t.Fatal("file should be deleted")
	}
}

func TestLocalStoreRejectsTraversal(t *testing.T) {
	store, err := NewLocalStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.Put(context.Background(), "../escape.txt", []byte("x"), "text/plain"); err == nil {
		t.Fatal("expected invalid key")
	}
}
