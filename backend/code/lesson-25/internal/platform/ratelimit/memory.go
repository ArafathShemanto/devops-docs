package ratelimit

import (
	"context"
	"sync"
	"time"
)

type counter struct {
	n    int64
	ends time.Time // when this window ends
}

// Memory counts in this process: nothing to install, but each copy of the
// app counts on its own, and a restart forgets every count.
type Memory struct {
	mu       sync.Mutex
	counters map[string]*counter
	swept    time.Time
}

func NewMemory() *Memory {
	return &Memory{counters: map[string]*counter{}}
}

func (m *Memory) Allow(_ context.Context, key string, limit int, window time.Duration) (Result, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := time.Now()
	m.sweep(now)
	c, ok := m.counters[key]
	if !ok || !now.Before(c.ends) { // first request, or the last window is over
		c = &counter{ends: now.Add(window)}
		m.counters[key] = c
	}
	c.n++
	return result(c.n, limit, c.ends.Sub(now)), nil
}

func (m *Memory) Reset(_ context.Context, key string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.counters, key)
	return nil
}

// sweep drops finished windows, at most once a minute, so the counts of
// every address that ever called don't stay in memory forever.
func (m *Memory) sweep(now time.Time) {
	if now.Sub(m.swept) < time.Minute {
		return
	}
	m.swept = now
	for k, c := range m.counters {
		if !now.Before(c.ends) {
			delete(m.counters, k)
		}
	}
}
