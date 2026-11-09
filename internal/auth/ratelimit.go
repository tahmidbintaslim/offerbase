package auth

import (
	"sync"
	"time"
)

const (
	maxFailures   = 10
	failureWindow = 15 * time.Minute
)

// limiter counts failed logins per email.
// shortcut: per-process memory, move to Postgres if we run more than one replica.
type limiter struct {
	mu       sync.Mutex
	failures map[string]window
}

type window struct {
	count int
	start time.Time
}

func (l *limiter) blocked(email string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	w, ok := l.failures[email]
	if !ok || time.Since(w.start) > failureWindow {
		return false
	}
	return w.count >= maxFailures
}

func (l *limiter) fail(email string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.failures == nil {
		l.failures = map[string]window{}
	}
	w := l.failures[email]
	if time.Since(w.start) > failureWindow {
		w = window{start: time.Now()}
	}
	w.count++
	l.failures[email] = w
}

func (l *limiter) reset(email string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.failures, email)
}
