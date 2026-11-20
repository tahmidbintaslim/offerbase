package tailor

import (
	"mime"
	"net/http"

	"github.com/offerbase/offerbase/internal/ai"
	"github.com/offerbase/offerbase/internal/auth"
	"github.com/offerbase/offerbase/internal/httpx"
)

type Handler struct{ Svc *Service }

func (h *Handler) Register(r *httpx.Router, require func(http.Handler) http.Handler) {
	r.Handle("POST /api/jobs/{id}/tailor", require(http.HandlerFunc(h.generate)))
	r.Handle("GET /api/jobs/{id}/tailored", require(http.HandlerFunc(h.listForJob)))
	r.Handle("GET /api/tailored/{id}", require(http.HandlerFunc(h.get)))
	r.Handle("PUT /api/tailored/{id}", require(http.HandlerFunc(h.put)))
	r.Handle("DELETE /api/tailored/{id}", require(http.HandlerFunc(h.delete)))
	r.Handle("GET /api/tailored/{id}/export", require(http.HandlerFunc(h.export)))
	r.Handle("POST /api/jobs/{id}/cover-letter", require(http.HandlerFunc(h.letter)))
	r.Handle("POST /api/jobs/{id}/interview-prep", require(http.HandlerFunc(h.prep)))
}

func (h *Handler) generate(w http.ResponseWriter, r *http.Request) {
	t, err := h.Svc.Generate(r.Context(), auth.UserID(r.Context()), r.PathValue("id"), ai.ChoiceFrom(r))
	if err != nil {
		httpx.Fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, t)
}

func (h *Handler) listForJob(w http.ResponseWriter, r *http.Request) {
	list, err := h.Svc.ListForJob(r.Context(), auth.UserID(r.Context()), r.PathValue("id"))
	if err != nil {
		httpx.Fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, list)
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	t, err := h.Svc.Get(r.Context(), auth.UserID(r.Context()), r.PathValue("id"))
	if err != nil {
		httpx.Fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, t)
}

func (h *Handler) put(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Content Content `json:"content"`
	}
	if err := httpx.Decode(w, r, &in); err != nil {
		httpx.Fail(w, r, err)
		return
	}
	t, err := h.Svc.Update(r.Context(), auth.UserID(r.Context()), r.PathValue("id"), in.Content)
	if err != nil {
		httpx.Fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, t)
}

func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	if err := h.Svc.Delete(r.Context(), auth.UserID(r.Context()), r.PathValue("id")); err != nil {
		httpx.Fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

var contentTypes = map[string]string{
	"pdf":  "application/pdf",
	"docx": "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
}

func (h *Handler) export(w http.ResponseWriter, r *http.Request) {
	u := auth.CurrentUser(r.Context())
	format := r.URL.Query().Get("format")
	b, name, err := h.Svc.Export(r.Context(), u.ID, u.Email, r.PathValue("id"), format)
	if err != nil {
		httpx.Fail(w, r, err)
		return
	}
	w.Header().Set("Content-Type", contentTypes[format])
	// FormatMediaType quotes the name and switches to RFC 2231 encoding for non-ASCII names.
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": name}))
	w.Header().Set("Cache-Control", "no-store")
	w.Write(b)
}

func (h *Handler) letter(w http.ResponseWriter, r *http.Request) {
	l, err := h.Svc.CoverLetter(r.Context(), auth.UserID(r.Context()), r.PathValue("id"), ai.ChoiceFrom(r))
	if err != nil {
		httpx.Fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, l)
}

func (h *Handler) prep(w http.ResponseWriter, r *http.Request) {
	p, err := h.Svc.InterviewPrep(r.Context(), auth.UserID(r.Context()), r.PathValue("id"), ai.ChoiceFrom(r))
	if err != nil {
		httpx.Fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, p)
}
