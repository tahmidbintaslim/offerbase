package main

import (
	"testing"
	"time"
)

func TestServerTimeouts(t *testing.T) {
	s := newServer(":0", nil)
	if s.ReadHeaderTimeout <= 0 || s.ReadTimeout <= 0 || s.IdleTimeout <= 0 {
		t.Errorf("ReadHeader=%v Read=%v Idle=%v, all must be set", s.ReadHeaderTimeout, s.ReadTimeout, s.IdleTimeout)
	}
	// A match makes two AI calls, each up to 60s, retried once after 2s on a 503.
	if s.WriteTimeout <= 244*time.Second {
		t.Errorf("WriteTimeout=%v would cut off a slow match", s.WriteTimeout)
	}
}
