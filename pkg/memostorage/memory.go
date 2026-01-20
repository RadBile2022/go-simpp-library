package memostorage

import (
	"context"
	"sync"
	"time"
)

func NewMemoryStorage() MemoStorage {
	return &memoryStorage{
		data: make(map[string]string),
		exps: make(map[string]time.Time),
	}
}

type memoryStorage struct {
	data map[string]string
	exps map[string]time.Time
	mx   sync.RWMutex
}

func (m *memoryStorage) ExpireTime(ctx context.Context, key string) (time.Duration, error) {
	m.mx.RLock()
	defer m.mx.RUnlock()
	exp, ok := m.exps[key]
	if !ok {
		return 0, nil
	}
	return time.Until(exp), nil
}

func (m *memoryStorage) Save(ctx context.Context, key string, v string) error {
	m.mx.Lock()
	defer m.mx.Unlock()
	m.data[key] = v
	return nil
}

func (m *memoryStorage) SaveE(ctx context.Context, key string, v string, exp time.Duration) error {
	m.Save(ctx, key, v)
	m.mx.Lock()
	defer m.mx.Unlock()
	m.exps[key] = time.Now().Add(exp)
	return nil
}

func (m *memoryStorage) Get(ctx context.Context, key string) (string, error) {
	m.mx.RLock()
	defer m.mx.RUnlock()
	exp, ok := m.exps[key]
	if ok && exp.Before(time.Now()) {
		m.Delete(ctx, key)
		return "", nil
	}
	v := m.data[key]
	return v, nil
}

func (m *memoryStorage) Delete(ctx context.Context, key string) error {
	m.mx.Lock()
	defer m.mx.Unlock()
	delete(m.data, key)
	delete(m.exps, key)
	return nil
}
