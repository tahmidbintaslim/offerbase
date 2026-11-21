package auth_test

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/offerbase/offerbase/internal/apitest"
	"github.com/offerbase/offerbase/internal/auth"
	"github.com/offerbase/offerbase/internal/dbtest"
	"github.com/offerbase/offerbase/internal/httpx"
)

// fakeClerk serves a JWKS and mints RS256 tokens signed by its key.
type fakeClerk struct {
	key *rsa.PrivateKey
	srv *httptest.Server
}

func newFakeClerk(t *testing.T) *fakeClerk {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	f := &fakeClerk{key: key}
	f.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b64 := base64.RawURLEncoding.EncodeToString
		json.NewEncoder(w).Encode(map[string]any{"keys": []map[string]string{{
			"kty": "RSA", "kid": "k1", "n": b64(key.N.Bytes()), "e": b64(big.NewInt(int64(key.E)).Bytes()),
		}}})
	}))
	t.Cleanup(f.srv.Close)
	return f
}

func (f *fakeClerk) token(t *testing.T, kid string, claims map[string]any, signer *rsa.PrivateKey) string {
	b64 := base64.RawURLEncoding.EncodeToString
	h, _ := json.Marshal(map[string]string{"alg": "RS256", "kid": kid, "typ": "JWT"})
	c, _ := json.Marshal(claims)
	unsigned := b64(h) + "." + b64(c)
	sum := sha256.Sum256([]byte(unsigned))
	sig, err := rsa.SignPKCS1v15(rand.Reader, signer, crypto.SHA256, sum[:])
	if err != nil {
		t.Fatal(err)
	}
	return unsigned + "." + b64(sig)
}

func (f *fakeClerk) claims(sub, email string) map[string]any {
	now := time.Now().Unix()
	return map[string]any{"sub": sub, "iss": f.srv.URL, "azp": "https://app.example", "exp": now + 60, "nbf": now - 5, "email": email}
}

func TestIssuerFromPublishableKey(t *testing.T) {
	got, err := auth.IssuerFromPublishableKey("pk_test_d2lyZWQtbW90aC00NTQzLmNsZXJrLmFjY291bnRzLmRldiQ")
	if err != nil || got != "https://wired-moth-4543.clerk.accounts.dev" {
		t.Fatalf("got %q, %v", got, err)
	}
	for _, bad := range []string{"", "sk_test_abc", "pk_test_!!!", "pk_live_" + base64.StdEncoding.EncodeToString([]byte("evil.com/x$"))} {
		if _, err := auth.IssuerFromPublishableKey(bad); err == nil {
			t.Errorf("%q: want error", bad)
		}
	}
}

func TestClerkVerify(t *testing.T) {
	f := newFakeClerk(t)
	c := &auth.Clerk{Issuer: f.srv.URL, AuthorizedParties: []string{"https://app.example"}}
	ctx := context.Background()
	if cl, err := c.Verify(ctx, f.token(t, "k1", f.claims("user_1", "a@x.com"), f.key)); err != nil || cl.Sub != "user_1" || cl.Email != "a@x.com" {
		t.Fatalf("valid token: %+v %v", cl, err)
	}
	other, _ := rsa.GenerateKey(rand.Reader, 2048)
	mod := func(k string, v any) map[string]any { m := f.claims("user_1", "a@x.com"); m[k] = v; return m }
	cases := map[string]string{
		"expired":     f.token(t, "k1", mod("exp", time.Now().Add(-time.Minute).Unix()), f.key),
		"future nbf":  f.token(t, "k1", mod("nbf", time.Now().Add(time.Minute).Unix()), f.key),
		"wrong iss":   f.token(t, "k1", mod("iss", "https://evil.example"), f.key),
		"wrong azp":   f.token(t, "k1", mod("azp", "https://evil.example"), f.key),
		"no sub":      f.token(t, "k1", mod("sub", ""), f.key),
		"forged sig":  f.token(t, "k1", f.claims("user_1", "a@x.com"), other),
		"unknown kid": f.token(t, "k2", f.claims("user_1", "a@x.com"), f.key),
		"garbage":     "not.a.jwt",
		"alg none":    base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"none","kid":"k1"}`)) + ".e30.",
	}
	for name, tok := range cases {
		if _, err := c.Verify(ctx, tok); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

func TestClerkBearerProvisionsUser(t *testing.T) {
	f := newFakeClerk(t)
	svc := &auth.Service{Pool: dbtest.New(t), AllowSignup: true}
	h := &auth.Handler{Svc: svc, Clerk: &auth.Clerk{Issuer: f.srv.URL}, PublishableKey: "pk_test_x"}
	r := httpx.NewRouter()
	h.Register(r)
	mux := httpx.RequireClientHeader(r.Mux)

	me := func(tok string) *httptest.ResponseRecorder {
		req := httptest.NewRequest("GET", "/api/me", nil)
		req.Header.Set("Authorization", "Bearer "+tok)
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, req)
		return w
	}
	var first, second auth.User
	w := me(f.token(t, "k1", f.claims("user_1", "New@X.com"), f.key))
	json.Unmarshal(w.Body.Bytes(), &first)
	if w.Code != 200 || first.Email != "new@x.com" {
		t.Fatalf("first sign-in: %d %s", w.Code, w.Body)
	}
	json.Unmarshal(me(f.token(t, "k1", f.claims("user_1", "new@x.com"), f.key)).Body.Bytes(), &second)
	if second.ID != first.ID {
		t.Fatalf("second sign-in made a new user: %s vs %s", second.ID, first.ID)
	}
	// An email owned by a local password account is never linked to a Clerk identity.
	if _, err := svc.Signup(context.Background(), "local@x.com", "twelve-chars-ok"); err != nil {
		t.Fatal(err)
	}
	if w := me(f.token(t, "k1", f.claims("user_2", "local@x.com"), f.key)); w.Code != 409 {
		t.Fatalf("email takeover: %d %s", w.Code, w.Body)
	}
	// Concurrent first requests for one Clerk user all succeed with the same account.
	tok := f.token(t, "k1", f.claims("user_race", "race@x.com"), f.key)
	codes := make(chan int, 8)
	for range 8 {
		go func() { codes <- me(tok).Code }()
	}
	for range 8 {
		if c := <-codes; c != 200 {
			t.Fatalf("concurrent first sign-in: %d", c)
		}
	}
	// An email change in Clerk is synced, unless the new address belongs to another account.
	var moved auth.User
	json.Unmarshal(me(f.token(t, "k1", f.claims("user_1", "Moved@X.com"), f.key)).Body.Bytes(), &moved)
	if moved.ID != first.ID || moved.Email != "moved@x.com" {
		t.Fatalf("email sync: %+v", moved)
	}
	if w := me(f.token(t, "k1", f.claims("user_1", "local@x.com"), f.key)); w.Code != 200 ||
		!strings.Contains(w.Body.String(), "moved@x.com") {
		t.Fatalf("email sync onto a taken address: %d %s", w.Code, w.Body)
	}
	if w := me(f.token(t, "k1", f.claims("user_3", ""), f.key)); w.Code != 401 {
		t.Fatalf("no email claim: %d", w.Code)
	}
	if w := me("forged"); w.Code != 401 {
		t.Fatalf("bad token: %d", w.Code)
	}
	// Hosted mode refuses the local password endpoints entirely.
	for _, p := range []string{"/api/auth/signup", "/api/auth/login"} {
		if w := apitest.Do(t, mux, "POST", p, creds{"new@x.com", "twelve-chars-ok"}, nil); w.Code != 403 ||
			!strings.Contains(w.Body.String(), "Use the hosted sign-in") {
			t.Fatalf("%s in hosted mode: %d %s", p, w.Code, w.Body)
		}
	}
	if w := apitest.Do(t, mux, "GET", "/api/config", nil, nil); !strings.Contains(w.Body.String(), "pk_test_x") {
		t.Fatalf("config: %s", w.Body)
	}
}
