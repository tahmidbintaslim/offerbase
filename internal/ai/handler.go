package ai

import (
	"net/http"

	"github.com/offerbase/offerbase/internal/auth"
	"github.com/offerbase/offerbase/internal/httpx"
)

type Handler struct{ Svc *Service }

func (h *Handler) Register(r *httpx.Router, require func(http.Handler) http.Handler) {
	r.Handle("POST /api/jobs/{id}/match", require(http.HandlerFunc(h.match)))
	r.Handle("GET /api/ai/status", require(http.HandlerFunc(h.status)))
}

func (h *Handler) match(w http.ResponseWriter, r *http.Request) {
	m, err := h.Svc.Match(r.Context(), auth.UserID(r.Context()), r.PathValue("id"), ChoiceFrom(r))
	if err != nil {
		httpx.Fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, m)
}

func (h *Handler) status(w http.ResponseWriter, r *http.Request) {
	st, err := h.Svc.Status(r.Context(), auth.UserID(r.Context()))
	if err != nil {
		httpx.Fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, st)
}

// ChoiceFrom reads the provider selection from the X-AI-* headers; no provider means the built-in one.
func ChoiceFrom(r *http.Request) Choice {
	c := Choice{Provider: r.Header.Get("X-AI-Provider"), Key: r.Header.Get("X-AI-Key"),
		BaseURL: r.Header.Get("X-AI-Base-URL"), Model: r.Header.Get("X-AI-Model")}
	if c.Provider == "" {
		c.Provider = "builtin"
	}
	return c
}
