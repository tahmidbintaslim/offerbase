package account

import (
	"net/http"

	"github.com/offerbase/offerbase/internal/auth"
	"github.com/offerbase/offerbase/internal/httpx"
)

type Handler struct {
	Svc  *Service
	Auth *auth.Handler
}

func (h *Handler) Register(r *httpx.Router, require func(http.Handler) http.Handler) {
	r.Handle("GET /api/export", require(http.HandlerFunc(h.export)))
	r.Handle("DELETE /api/account", require(http.HandlerFunc(h.delete)))
}

func (h *Handler) export(w http.ResponseWriter, r *http.Request) {
	ex, err := h.Svc.Export(r.Context(), auth.CurrentUser(r.Context()))
	if err != nil {
		httpx.Fail(w, r, err)
		return
	}
	w.Header().Set("Content-Disposition", `attachment; filename="offerbase-export.json"`)
	httpx.JSON(w, http.StatusOK, ex)
}

func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	if err := h.Svc.Auth.DeleteUser(r.Context(), auth.UserID(r.Context())); err != nil {
		httpx.Fail(w, r, err)
		return
	}
	h.Auth.ClearCookie(w)
	w.WriteHeader(http.StatusNoContent)
}
