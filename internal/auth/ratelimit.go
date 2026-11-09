package auth

import (
	"sync"
	"time"
)

const (
	maxAttempts   = 10
	failureWindow = 15 * time.Minute
)

// maxTracked bounds limiter memory (keys are ≤254-byte emails). Var so tests can lower it.
var maxTracked = 100_000

// limiter counts login attempts per email. Attempts are counted before the password
// check, so concurrent requests cannot slip past the limit; a success resets the count.
// shortcut: per-process memory, move to Postgres if we run more than one replica.
type limiter struct {
	mu       sync.Mutex
	failures map[string]window
}

type window struct {
	count int
	start time.Time
}

// attempt records one attempt and reports whether it may proceed.
func (l *limiter) attempt(email string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.failures == nil {
		l.failures = map[string]window{}
	}
	w, ok := l.failures[email]
	if !ok && len(l.failures) >= maxTracked {
		l.sweep()
	}
	if time.Since(w.start) > failureWindow {
		w = window{start: time.Now()}
	}
	if w.count >= maxAttempts {
		return false
	}
	w.count++
	l.failures[email] = w
	return true
}

// sweep drops expired windows; if the map is still full, it starts over rather than grow.
func (l *limiter) sweep() {
	for k, w := range l.failures {
		if time.Since(w.start) > failureWindow {
			delete(l.failures, k)
		}
	}
	if len(l.failures) >= maxTracked {
		clear(l.failures)
	}
}

func (l *limiter) reset(email string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.failures, email)
}
