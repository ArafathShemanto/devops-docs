package cache

import (
	"context"
	"strconv"
	"sync"
	"time"
)

// maxItems keeps the memory cache from growing without end.
const maxItems = 10_000

type item struct {
	value   []byte
	expires time.Time // zero: never
}

func (it item) expired(now time.Time) bool {
	return !it.expires.IsZero() && now.After(it.expires)
}

// Memory is a cache in this process's memory: nothing to install, but each
// copy of the app has its own, and a restart empties it.
type Memory struct {
	mu    sync.Mutex // requests run at the same time; the map is not safe for that
	items map[string]item
}

func NewMemory() *Memory {
	return &Memory{items: map[string]item{}}
}

func (m *Memory) Get(_ context.Context, key string) ([]byte, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	it, ok := m.items[key]
	if !ok || it.expired(time.Now()) {
		delete(m.items, key)
		return nil, ErrMiss
	}
	return it.value, nil
}

func (m *Memory) Set(_ context.Context, key string, value []byte, ttl time.Duration) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := time.Now()
	if len(m.items) >= maxItems {
		// Full: drop what ran out. Still full? Keep nothing new.
		for k, it := range m.items {
			if it.expired(now) {
				delete(m.items, k)
			}
		}
		if len(m.items) >= maxItems {
			return nil
		}
	}
	m.items[key] = item{value: value, expires: now.Add(ttl)}
	return nil
}

func (m *Memory) Incr(_ context.Context, key string) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	n, _ := strconv.ParseInt(string(m.items[key].value), 10, 64) // missing: 0
	n++
	m.items[key] = item{value: []byte(strconv.FormatInt(n, 10))}
	return n, nil
}
