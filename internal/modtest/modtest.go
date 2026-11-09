// Package modtest wires a module's handler behind real auth for handler tests.
package modtest

import (
	"net/http"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/offerbase/offerbase/internal/apitest"
	"github.com/offerbase/offerbase/internal/auth"
	"github.com/offerbase/offerbase/internal/dbtest"
	"github.com/offerbase/offerbase/internal/httpx"
)

// Env is a fresh database, an http.Handler with auth routes plus the module's routes, and two users.
type Env struct {
	Pool         *pgxpool.Pool
	Auth         *auth.Service
	H            http.Handler
	A, B         auth.User
	CookA, CookB *http.Cookie
}

// Setup creates Env; register adds the module routes using the given auth middleware.
func Setup(t *testing.T, register func(pool *pgxpool.Pool, r *httpx.Router, require func(http.Handler) http.Handler)) *Env {
	t.Helper()
	pool := dbtest.New(t)
	svc := &auth.Service{Pool: pool, AllowSignup: true}
	ah := &auth.Handler{Svc: svc}
	r := httpx.NewRouter()
	ah.Register(r)
	register(pool, r, ah.Require)
	e := &Env{Pool: pool, Auth: svc, H: httpx.RequireClientHeader(r.Mux)}
	e.A, e.CookA = apitest.NewUser(t, svc)
	e.B, e.CookB = apitest.NewUser(t, svc)
	return e
}
