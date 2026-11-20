package review

import (
	"net/http"

	"github.com/offerbase/offerbase/internal/ai"
	"github.com/offerbase/offerbase/internal/auth"
	"github.com/offerbase/offerbase/internal/httpx"
)

type Handler struct{ Svc *Service }

func (h *Handler) Register(r *httpx.Router, require func(http.Handler) http.Handler) {
	r.Handle("POST /api/resumes/{id}/check", require(http.HandlerFunc(h.check)))
	r.Handle("POST /api/check", require(http.HandlerFunc(h.checkText)))
	r.Handle("GET /api/jobs/{id}/ats", require(http.HandlerFunc(h.ats)))
}

func (h *Handler) check(w http.ResponseWriter, r *http.Request) {
	out, err := h.Svc.Check(r.Context(), auth.UserID(r.Context()), r.PathValue("id"), ai.ChoiceFrom(r))
	if err != nil {
		httpx.Fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}

// ats takes the resume as ?resume_id=; an unknown, foreign or malformed id is a 404 like the job's.
func (h *Handler) ats(w http.ResponseWriter, r *http.Request) {
	out, err := h.Svc.ATS(r.Context(), auth.UserID(r.Context()), r.PathValue("id"), r.URL.Query().Get("resume_id"))
	if err != nil {
		httpx.Fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}

func (h *Handler) checkText(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Text string `json:"text"`
	}
	if err := httpx.Decode(w, r, &in); err != nil {
		httpx.Fail(w, r, err)
		return
	}
	out, err := h.Svc.CheckText(r.Context(), auth.UserID(r.Context()), in.Text, ai.ChoiceFrom(r))
	if err != nil {
		httpx.Fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}
