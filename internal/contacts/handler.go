package contacts

import (
	"net/http"

	"github.com/offerbase/offerbase/internal/auth"
	"github.com/offerbase/offerbase/internal/httpx"
)

type Handler struct{ Svc *Service }

func (h *Handler) Register(r *httpx.Router, require func(http.Handler) http.Handler) {
	r.Handle("GET /api/contacts", require(http.HandlerFunc(h.list)))
	r.Handle("POST /api/contacts", require(http.HandlerFunc(h.create)))
	r.Handle("GET /api/contacts/{id}", require(http.HandlerFunc(h.get)))
	r.Handle("PATCH /api/contacts/{id}", require(http.HandlerFunc(h.update)))
	r.Handle("DELETE /api/contacts/{id}", require(http.HandlerFunc(h.delete)))
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	list, err := h.Svc.List(r.Context(), auth.UserID(r.Context()), r.URL.Query().Get("job_id"))
	if err != nil {
		httpx.Fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, list)
}

type createRequest struct {
	JobID         *string `json:"job_id"`
	Name          string  `json:"name"`
	Company       string  `json:"company"`
	Role          string  `json:"role"`
	Email         string  `json:"email"`
	Link          string  `json:"link"`
	Notes         string  `json:"notes"`
	LastContacted *string `json:"last_contacted"`
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	var in createRequest
	if err := httpx.Decode(w, r, &in); err != nil {
		httpx.Fail(w, r, err)
		return
	}
	c, err := h.Svc.Create(r.Context(), auth.UserID(r.Context()), Contact{JobID: in.JobID, Name: in.Name,
		Company: in.Company, Role: in.Role, Email: in.Email, Link: in.Link, Notes: in.Notes, LastContacted: in.LastContacted})
	if err != nil {
		httpx.Fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, c)
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	c, err := h.Svc.Get(r.Context(), auth.UserID(r.Context()), r.PathValue("id"))
	if err != nil {
		httpx.Fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, c)
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	var p Patch
	if err := httpx.Decode(w, r, &p); err != nil {
		httpx.Fail(w, r, err)
		return
	}
	c, err := h.Svc.Update(r.Context(), auth.UserID(r.Context()), r.PathValue("id"), p)
	if err != nil {
		httpx.Fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, c)
}

func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	if err := h.Svc.Delete(r.Context(), auth.UserID(r.Context()), r.PathValue("id")); err != nil {
		httpx.Fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
