// Package httpx holds the small HTTP helpers every module handler uses.
package httpx

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/offerbase/offerbase/internal/apperr"
)

const maxBody = 1 << 20 // 1 MiB

// Router wraps ServeMux and records registered patterns so tests can diff them against the OpenAPI spec.
type Router struct {
	Mux      *http.ServeMux
	Patterns []string
}

func NewRouter() *Router { return &Router{Mux: http.NewServeMux()} }

func (r *Router) Handle(pattern string, h http.Handler) {
	r.Mux.Handle(pattern, h)
	r.Patterns = append(r.Patterns, pattern)
}

// Decode reads a JSON body into v: max 1 MiB, unknown fields rejected.
func Decode(w http.ResponseWriter, r *http.Request, v any) error {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBody))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			return err
		}
		return apperr.Invalid("invalid JSON body: " + err.Error())
	}
	return nil
}

// JSON writes v as a JSON response with the given status.
func JSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

var statusByKind = map[apperr.Kind]int{
	apperr.KindInvalid:       http.StatusBadRequest,
	apperr.KindNotFound:      http.StatusNotFound,
	apperr.KindConflict:      http.StatusConflict,
	apperr.KindForbidden:     http.StatusForbidden,
	apperr.KindUnauthorized:  http.StatusUnauthorized,
	apperr.KindRateLimited:   http.StatusTooManyRequests,
	apperr.KindUpstream:      http.StatusBadGateway,
	apperr.KindUnavailable:   http.StatusServiceUnavailable,
	apperr.KindTooLarge:      http.StatusRequestEntityTooLarge,
	apperr.KindUnsupported:   http.StatusUnsupportedMediaType,
	apperr.KindUnprocessable: http.StatusUnprocessableEntity,
}

// Fail maps err to a status and writes {"error": msg}. Unknown errors are logged
// (route only, never bodies) and returned as a generic 500.
func Fail(w http.ResponseWriter, r *http.Request, err error) {
	var ae *apperr.Error
	var tooBig *http.MaxBytesError
	var pgErr *pgconn.PgError
	switch {
	// Postgres rejects NUL bytes in text (22021) and jsonb (22P05): that is bad input, not a server fault.
	case errors.As(err, &pgErr) && (pgErr.Code == "22021" || pgErr.Code == "22P05"):
		JSON(w, http.StatusBadRequest, map[string]string{"error": "text must not contain NUL characters"})
	case errors.As(err, &ae):
		JSON(w, statusByKind[ae.Kind], map[string]string{"error": ae.Msg})
	case errors.As(err, &tooBig):
		JSON(w, http.StatusRequestEntityTooLarge, map[string]string{"error": "request body too large"})
	default:
		slog.Error("request failed", "method", r.Method, "route", r.Pattern, "err", err)
		JSON(w, http.StatusInternalServerError, map[string]string{"error": "internal error"})
	}
}

// RequireClientHeader blocks cross-site form posts: state-changing requests must
// carry X-Offerbase-Client, which browsers only send cross-origin after a CORS preflight.
func RequireClientHeader(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet, http.MethodHead, http.MethodOptions:
		default:
			if r.Header.Get("X-Offerbase-Client") == "" {
				JSON(w, http.StatusForbidden, map[string]string{"error": "missing X-Offerbase-Client header"})
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}
