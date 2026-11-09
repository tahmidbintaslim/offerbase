package applications

import (
	"net/http"

	"github.com/offerbase/offerbase/internal/auth"
	"github.com/offerbase/offerbase/internal/httpx"
)

type Handler struct{ Svc *Service }

func (h *Handler) Register(r *httpx.Router, require func(http.Handler) http.Handler) {
	r.Handle("GET /api/applications", require(http.HandlerFunc(h.list)))
	r.Handle("POST /api/applications", require(http.HandlerFunc(h.create)))
	r.Handle("GET /api/applications/{id}", require(http.HandlerFunc(h.get)))
	r.Handle("PATCH /api/applications/{id}", require(http.HandlerFunc(h.update)))
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	list, err := h.Svc.List(r.Context(), auth.UserID(r.Context()), r.URL.Query().Get("status"))
	if err != nil {
		httpx.Fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, list)
}

type createRequest struct {
	JobID  string `json:"job_id"`
	Status string `json:"status"`
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	var in createRequest
	if err := httpx.Decode(w, r, &in); err != nil {
		httpx.Fail(w, r, err)
		return
	}
	a, err := h.Svc.Create(r.Context(), auth.UserID(r.Context()), in.JobID, in.Status)
	if err != nil {
		httpx.Fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, a)
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	a, err := h.Svc.Get(r.Context(), auth.UserID(r.Context()), r.PathValue("id"))
	if err != nil {
		httpx.Fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, a)
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	var p Patch
	if err := httpx.Decode(w, r, &p); err != nil {
		httpx.Fail(w, r, err)
		return
	}
	a, err := h.Svc.Update(r.Context(), auth.UserID(r.Context()), r.PathValue("id"), p)
	if err != nil {
		httpx.Fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, a)
}
