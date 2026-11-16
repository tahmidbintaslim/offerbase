package jobs

import (
	"net/http"

	"github.com/offerbase/offerbase/internal/auth"
	"github.com/offerbase/offerbase/internal/httpx"
)

type Handler struct{ Svc *Service }

func (h *Handler) Register(r *httpx.Router, require func(http.Handler) http.Handler) {
	r.Handle("GET /api/jobs", require(http.HandlerFunc(h.list)))
	r.Handle("POST /api/jobs", require(http.HandlerFunc(h.capture)))
	r.Handle("GET /api/jobs/{id}", require(http.HandlerFunc(h.get)))
	r.Handle("PATCH /api/jobs/{id}", require(http.HandlerFunc(h.update)))
	r.Handle("DELETE /api/jobs/{id}", require(http.HandlerFunc(h.delete)))
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	list, err := h.Svc.List(r.Context(), auth.UserID(r.Context()))
	if err != nil {
		httpx.Fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, list)
}

type captureRequest struct {
	URL            string         `json:"url"`
	Company        string         `json:"company"`
	Title          string         `json:"title"`
	Location       string         `json:"location"`
	Description    string         `json:"description"`
	Source         string         `json:"source"`
	SalaryMin      *int           `json:"salary_min"`
	SalaryMax      *int           `json:"salary_max"`
	SalaryCurrency string         `json:"salary_currency"`
	Deadline       *string        `json:"deadline"`
	Excitement     *int           `json:"excitement"`
	Notes          map[string]any `json:"notes"`
}

func (h *Handler) capture(w http.ResponseWriter, r *http.Request) {
	var in captureRequest
	if err := httpx.Decode(w, r, &in); err != nil {
		httpx.Fail(w, r, err)
		return
	}
	j, created, err := h.Svc.Capture(r.Context(), auth.UserID(r.Context()), Job{URL: in.URL, Company: in.Company,
		Title: in.Title, Location: in.Location, Description: in.Description, Source: in.Source,
		SalaryMin: in.SalaryMin, SalaryMax: in.SalaryMax, SalaryCurrency: in.SalaryCurrency, Deadline: in.Deadline,
		Excitement: in.Excitement, Notes: in.Notes})
	if err != nil {
		httpx.Fail(w, r, err)
		return
	}
	status := http.StatusOK
	if created {
		status = http.StatusCreated
	}
	httpx.JSON(w, status, j)
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	j, err := h.Svc.Get(r.Context(), auth.UserID(r.Context()), r.PathValue("id"))
	if err != nil {
		httpx.Fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, j)
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	var p Patch
	if err := httpx.Decode(w, r, &p); err != nil {
		httpx.Fail(w, r, err)
		return
	}
	j, err := h.Svc.Update(r.Context(), auth.UserID(r.Context()), r.PathValue("id"), p)
	if err != nil {
		httpx.Fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, j)
}

func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	if err := h.Svc.Delete(r.Context(), auth.UserID(r.Context()), r.PathValue("id")); err != nil {
		httpx.Fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
