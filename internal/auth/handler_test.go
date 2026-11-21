package auth_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"testing"

	"github.com/offerbase/offerbase/internal/apitest"
	"github.com/offerbase/offerbase/internal/auth"
	"github.com/offerbase/offerbase/internal/dbtest"
	"github.com/offerbase/offerbase/internal/httpx"
)

func setup(t *testing.T, allowSignup bool) (*auth.Service, http.Handler) {
	svc := &auth.Service{Pool: dbtest.New(t), AllowSignup: allowSignup}
	h := &auth.Handler{Svc: svc}
	r := httpx.NewRouter()
	h.Register(r)
	return svc, httpx.RequireClientHeader(r.Mux)
}

type creds struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func sessionCookie(w interface{ Result() *http.Response }) *http.Cookie {
	for _, c := range w.Result().Cookies() {
		if c.Name == "ob_session" {
			return c
		}
	}
	return nil
}

func TestSignupLoginFlow(t *testing.T) {
	_, h := setup(t, true)
	w := apitest.Do(t, h, "POST", "/api/auth/signup", creds{"  Bob@X.com ", "twelve-chars-ok"}, nil)
	if w.Code != 201 {
		t.Fatalf("signup: %d %s", w.Code, w.Body)
	}
	var u auth.User
	json.Unmarshal(w.Body.Bytes(), &u)
	if u.Email != "bob@x.com" || u.ID == "" {
		t.Fatalf("user = %+v", u)
	}
	if strings.Contains(w.Body.String(), "password") {
		t.Fatal("signup response leaks password field")
	}
	w = apitest.Do(t, h, "POST", "/api/auth/login", creds{"bob@x.com", "twelve-chars-ok"}, nil)
	c := sessionCookie(w)
	if w.Code != 200 || c == nil || !c.HttpOnly || c.SameSite != http.SameSiteLaxMode {
		t.Fatalf("login: %d cookie=%+v", w.Code, c)
	}
	if w := apitest.Do(t, h, "GET", "/api/me", nil, c); w.Code != 200 || !strings.Contains(w.Body.String(), "bob@x.com") {
		t.Fatalf("me: %d %s", w.Code, w.Body)
	}
	if w := apitest.Do(t, h, "POST", "/api/auth/logout", nil, c); w.Code != 204 {
		t.Fatalf("logout: %d", w.Code)
	}
	if w := apitest.Do(t, h, "GET", "/api/me", nil, c); w.Code != 401 {
		t.Fatalf("me after logout: %d", w.Code)
	}
	if w := apitest.Do(t, h, "GET", "/api/me", nil, nil); w.Code != 401 {
		t.Fatalf("me without cookie: %d", w.Code)
	}
}

func TestSignupRules(t *testing.T) {
	_, h := setup(t, true)
	if w := apitest.Do(t, h, "POST", "/api/auth/signup", creds{"a@x.com", "elevenchars"}, nil); w.Code != 400 {
		t.Fatalf("short password: %d", w.Code)
	}
	if w := apitest.Do(t, h, "POST", "/api/auth/signup", creds{"not-an-email", "twelve-chars-ok"}, nil); w.Code != 400 {
		t.Fatalf("bad email: %d", w.Code)
	}
	apitest.Do(t, h, "POST", "/api/auth/signup", creds{"bob@x.com", "twelve-chars-ok"}, nil)
	if w := apitest.Do(t, h, "POST", "/api/auth/signup", creds{"BOB@x.com", "twelve-chars-ok"}, nil); w.Code != 409 {
		t.Fatalf("duplicate: %d", w.Code)
	}

	_, closed := setup(t, false)
	if w := apitest.Do(t, closed, "POST", "/api/auth/signup", creds{"first@x.com", "twelve-chars-ok"}, nil); w.Code != 201 {
		t.Fatalf("first user with signup closed: %d", w.Code)
	}
	if w := apitest.Do(t, closed, "POST", "/api/auth/signup", creds{"second@x.com", "twelve-chars-ok"}, nil); w.Code != 403 {
		t.Fatalf("second user with signup closed: %d", w.Code)
	}
}

func TestLoginFailures(t *testing.T) {
	_, h := setup(t, true)
	apitest.Do(t, h, "POST", "/api/auth/signup", creds{"bob@x.com", "twelve-chars-ok"}, nil)
	const want = `{"error":"invalid email or password"}`
	w := apitest.Do(t, h, "POST", "/api/auth/login", creds{"bob@x.com", "wrong-password!"}, nil)
	if w.Code != 401 || strings.TrimSpace(w.Body.String()) != want {
		t.Fatalf("wrong password: %d %s", w.Code, w.Body)
	}
	w = apitest.Do(t, h, "POST", "/api/auth/login", creds{"nobody@x.com", "wrong-password!"}, nil)
	if w.Code != 401 || strings.TrimSpace(w.Body.String()) != want {
		t.Fatalf("unknown email: %d %s", w.Code, w.Body)
	}
	for i := 0; i < 9; i++ { // 1 failure already recorded above → 10 total
		apitest.Do(t, h, "POST", "/api/auth/login", creds{"bob@x.com", "wrong-password!"}, nil)
	}
	if w := apitest.Do(t, h, "POST", "/api/auth/login", creds{"bob@x.com", "twelve-chars-ok"}, nil); w.Code != 429 {
		t.Fatalf("11th attempt: %d, want 429", w.Code)
	}
}

func TestNewUserHelper(t *testing.T) {
	svc, h := setup(t, true)
	u, c := apitest.NewUser(t, svc)
	if w := apitest.Do(t, h, "GET", "/api/me", nil, c); w.Code != 200 || !strings.Contains(w.Body.String(), u.ID) {
		t.Fatalf("helper session: %d %s", w.Code, w.Body)
	}
}

func TestLoginEdgeInputs(t *testing.T) {
	_, h := setup(t, true)
	if w := apitest.Do(t, h, "POST", "/api/auth/login", creds{"a\u0000@x.com", "whatever-password"}, nil); w.Code != 401 {
		t.Fatalf("NUL email: %d %s", w.Code, w.Body)
	}
	if w := apitest.Do(t, h, "POST", "/api/auth/signup", creds{"a\u0000@x.com", "whatever-password"}, nil); w.Code != 400 {
		t.Fatalf("NUL email signup: %d %s", w.Code, w.Body)
	}
	if w := apitest.Do(t, h, "POST", "/api/auth/login", creds{strings.Repeat("a", 300) + "@x.com", "whatever-password"}, nil); w.Code != 401 {
		t.Fatalf("huge email: %d", w.Code)
	}
}

func TestLoginLimiterHoldsUnderConcurrency(t *testing.T) {
	_, h := setup(t, true)
	apitest.Do(t, h, "POST", "/api/auth/signup", creds{"bob@x.com", "twelve-chars-ok"}, nil)
	codes := make(chan int, 40)
	var wg sync.WaitGroup
	for i := 0; i < 40; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			codes <- apitest.Do(t, h, "POST", "/api/auth/login", creds{"bob@x.com", "wrong-password!"}, nil).Code
		}()
	}
	wg.Wait()
	close(codes)
	got := map[int]int{}
	for c := range codes {
		got[c]++
	}
	if got[401] > 10 || got[401]+got[429] != 40 {
		t.Fatalf("40 concurrent wrong logins: %v, want at most 10 x 401 and the rest 429", got)
	}
}
