// Package apitest has helpers for handler tests.
package apitest

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/offerbase/offerbase/internal/auth"
)

// NewUser signs up a random user and returns it with a valid session cookie.
func NewUser(t *testing.T, svc *auth.Service) (auth.User, *http.Cookie) {
	t.Helper()
	b := make([]byte, 6)
	rand.Read(b)
	email := "user-" + hex.EncodeToString(b) + "@example.com"
	ctx := context.Background()
	if _, err := svc.Signup(ctx, email, "test-password-123"); err != nil {
		t.Fatalf("signup: %v", err)
	}
	token, u, err := svc.Login(ctx, email, "test-password-123")
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	return u, &http.Cookie{Name: "ob_session", Value: token}
}

// Do sends a JSON request (with the CSRF header) to h and returns the recorder.
func Do(t *testing.T, h http.Handler, method, path string, body any, c *http.Cookie) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatalf("encode body: %v", err)
		}
	}
	r := httptest.NewRequest(method, path, &buf)
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("X-Offerbase-Client", "test")
	if c != nil {
		r.AddCookie(c)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}
