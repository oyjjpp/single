package cache

import (
	"context"
	"testing"
	"time"
)

func TestMemoryStoreSetGetExpire(t *testing.T) {
	store := NewMemory()
	ctx := context.Background()
	if err := store.Set(ctx, "admin:session:1:1:abc", "token", 20*time.Millisecond); err != nil {
		t.Fatal(err)
	}
	value, err := store.Get(ctx, "admin:session:1:1:abc")
	if err != nil || value != "token" {
		t.Fatalf("got %q err %v", value, err)
	}
	time.Sleep(30 * time.Millisecond)
	if _, err := store.Get(ctx, "admin:session:1:1:abc"); err != ErrMiss {
		t.Fatalf("expected miss, got %v", err)
	}
}

func TestMemoryStoreScanAndIncr(t *testing.T) {
	store := NewMemory()
	ctx := context.Background()
	_ = store.Set(ctx, "admin:session:1:1:a", "1", time.Minute)
	_ = store.Set(ctx, "admin:session:1:2:b", "2", time.Minute)
	keys, err := store.ScanKeys(ctx, "admin:session:1:*")
	if err != nil {
		t.Fatal(err)
	}
	if len(keys) != 2 {
		t.Fatalf("got %d keys", len(keys))
	}
	n, err := store.IncrExpire(ctx, "admin:login_fail:ip:admin", time.Minute)
	if err != nil || n != 1 {
		t.Fatalf("incr %d err %v", n, err)
	}
	n, err = store.IncrExpire(ctx, "admin:login_fail:ip:admin", time.Minute)
	if err != nil || n != 2 {
		t.Fatalf("incr %d err %v", n, err)
	}
}
