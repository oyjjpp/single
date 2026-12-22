package storage

import "context"

// Object is a stored file descriptor. Concrete backends can be added later.
type Object struct {
	Key         string
	ContentType string
	Size        int64
}

// Store is the object storage boundary reserved for file management.
type Store interface {
	Put(ctx context.Context, key string, data []byte, contentType string) (Object, error)
	Get(ctx context.Context, key string) ([]byte, Object, error)
	Delete(ctx context.Context, key string) error
}
