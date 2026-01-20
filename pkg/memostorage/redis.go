package memostorage

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

func NewRedisStorage(client *redis.Client) MemoStorage {
	return &redisStorage{
		client: client,
	}
}

type redisStorage struct {
	client *redis.Client
	mx     sync.RWMutex
}

func (s *redisStorage) ExpireTime(ctx context.Context, key string) (time.Duration, error) {
	fmt.Println("peruri.redisStorage.ExpireTime was called")
	s.mx.RLock()
	defer s.mx.RUnlock()
	return s.client.ExpireTime(ctx, key).Result()
}

func (s *redisStorage) Save(ctx context.Context, key string, v string) error {
	fmt.Println("peruri.redisStorage.Save was called")
	s.mx.Lock()
	defer s.mx.Unlock()
	if err := s.client.Set(ctx, key, v, 0).Err(); err != nil {
		return err
	}
	return nil
}

func (s *redisStorage) SaveE(ctx context.Context, key string, v string, exp time.Duration) error {
	fmt.Println("peruri.redisStorage.SaveE was called")
	s.mx.Lock()
	defer s.mx.Unlock()
	if err := s.client.SetEx(ctx, key, v, exp).Err(); err != nil {
		return err
	}
	return nil
}

func (s *redisStorage) Get(ctx context.Context, key string) (string, error) {
	fmt.Println("peruri.redisStorage.Get was called")
	s.mx.RLock()
	defer s.mx.RUnlock()
	res, err := s.client.Get(ctx, key).Result()
	if err != nil {
		return "", err
	}
	return res, nil
}

func (s *redisStorage) Delete(ctx context.Context, key string) error {
	fmt.Println("peruri.redisStorage.Delete was called")
	s.mx.Lock()
	defer s.mx.Unlock()
	if err := s.client.Del(ctx, key).Err(); err != nil {
		return err
	}
	return nil
}
