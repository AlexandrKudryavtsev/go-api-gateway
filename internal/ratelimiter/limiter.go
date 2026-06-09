package ratelimiter

import (
	"sync"
	"time"
)

type entry struct {
	Count       int
	WindowStart time.Time
}

type Limiter struct {
	counters       map[string]*entry
	mu             sync.Mutex
	windowDuration time.Duration
}

func New() *Limiter {
	return &Limiter{
		counters:       map[string]*entry{},
		windowDuration: 1 * time.Minute,
	}
}

func (l *Limiter) Allow(routeID, client string, limit int) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	key := routeID + "/" + client

	ent, ok := l.counters[key]
	now := time.Now()

	if !ok {
		l.counters[key] = &entry{
			Count:       1,
			WindowStart: now,
		}

		return true
	}

	if ent.WindowStart.Add(l.windowDuration).Before(now) {
		ent.Count = 0
		ent.WindowStart = now
	}

	ent.Count++

	if ent.Count > limit {
		return false
	}

	return true
}
