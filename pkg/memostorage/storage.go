package memostorage

import (
	"context"
	"time"
)

type MemoStorage interface {
	Save(ctx context.Context, key string, v string) error
	SaveE(ctx context.Context, key string, v string, exp time.Duration) error
	Get(ctx context.Context, key string) (string, error)
	Delete(ctx context.Context, key string) error
	ExpireTime(ctx context.Context, key string) (time.Duration, error)
}
