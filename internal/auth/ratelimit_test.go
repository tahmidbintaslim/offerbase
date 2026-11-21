package auth

import (
	"fmt"
	"testing"
)

func TestLimiterIsBounded(t *testing.T) {
	old := maxTracked
	maxTracked = 100
	defer func() { maxTracked = old }()
	var l limiter
	for i := 0; i < 1000; i++ {
		l.attempt(fmt.Sprintf("u%d@x.com", i))
	}
	if n := len(l.failures); n > 100 {
		t.Fatalf("limiter tracks %d keys, cap is 100", n)
	}
}
