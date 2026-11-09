package evidence

import (
	"net/http"

	"github.com/offerbase/offerbase/internal/auth"
	"github.com/offerbase/offerbase/internal/httpx"
)

type Handler struct{ Svc *Service }

func (h *Handler) Register(r *httpx.Router, require func(http.Handler) http.Handler) {
	r.Handle("GET /api/evidence", require(http.HandlerFunc(h.list)))
	r.Handle("POST /api/evidence", require(http.HandlerFunc(h.create)))
	r.Handle("GET /api/evidence/{id}", require(http.HandlerFunc(h.get)))
	r.Handle("PATCH /api/evidence/{id}", require(http.HandlerFunc(h.update)))
	r.Handle("DELETE /api/evidence/{id}", require(http.HandlerFunc(h.delete)))
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	items, err := h.Svc.List(r.Context(), auth.UserID(r.Context()),
		Filter{Kind: q.Get("kind"), Query: q.Get("q"), VerifiedOnly: q.Get("verified") == "true"})
	if err != nil {
		httpx.Fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, items)
}

// createRequest omits server-managed fields so clients cannot set id or timestamps.
type createRequest struct {
	ParentID *string        `json:"parent_id"`
	Kind     string         `json:"kind"`
	Title    string         `json:"title"`
	Body     string         `json:"body"`
	Details  map[string]any `json:"details"`
	Source   string         `json:"source"`
	Verified bool           `json:"verified"`
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	var in createRequest
	if err := httpx.Decode(w, r, &in); err != nil {
		httpx.Fail(w, r, err)
		return
	}
	it, err := h.Svc.Create(r.Context(), auth.UserID(r.Context()), Item{ParentID: in.ParentID, Kind: in.Kind,
		Title: in.Title, Body: in.Body, Details: in.Details, Source: in.Source, Verified: in.Verified})
	if err != nil {
		httpx.Fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, it)
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	it, err := h.Svc.Get(r.Context(), auth.UserID(r.Context()), r.PathValue("id"))
	if err != nil {
		httpx.Fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, it)
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	var p Patch
	if err := httpx.Decode(w, r, &p); err != nil {
		httpx.Fail(w, r, err)
		return
	}
	it, err := h.Svc.Update(r.Context(), auth.UserID(r.Context()), r.PathValue("id"), p)
	if err != nil {
		httpx.Fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, it)
}

func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	if err := h.Svc.Delete(r.Context(), auth.UserID(r.Context()), r.PathValue("id")); err != nil {
		httpx.Fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
