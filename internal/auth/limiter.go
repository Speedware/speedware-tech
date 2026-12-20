package auth

import (
	"sync"
	"time"
)

type usage struct {
	count int
	until time.Time
}

type Limiter struct {
	max    int
	window time.Duration
	mu     sync.Mutex
	used   map[string]usage
}

func NewLimiter(max int, window time.Duration) *Limiter {
	return &Limiter{max: max, window: window, used: map[string]usage{}}
}

func (l *Limiter) Allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	for other, entry := range l.used {
		if now.After(entry.until) {
			delete(l.used, other)
		}
	}
	entry, ok := l.used[key]
	if !ok {
		entry.until = now.Add(l.window)
	}
	if entry.count >= l.max {
		return false
	}
	entry.count++
	l.used[key] = entry
	return true
}

func (l *Limiter) Reset(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.used, key)
}
