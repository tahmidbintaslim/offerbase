package resumes

import (
	"errors"
	"io"
	"mime"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/offerbase/offerbase/internal/ai"
	"github.com/offerbase/offerbase/internal/apperr"
	"github.com/offerbase/offerbase/internal/auth"
	"github.com/offerbase/offerbase/internal/httpx"
)

type Handler struct{ Svc *Service }

func (h *Handler) Register(r *httpx.Router, require func(http.Handler) http.Handler) {
	r.Handle("GET /api/resumes", require(http.HandlerFunc(h.list)))
	r.Handle("POST /api/resumes", require(http.HandlerFunc(h.create)))
	r.Handle("GET /api/resumes/{id}", require(http.HandlerFunc(h.get)))
	r.Handle("DELETE /api/resumes/{id}", require(http.HandlerFunc(h.delete)))
	r.Handle("POST /api/resumes/{id}/extract", require(http.HandlerFunc(h.extract)))
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	list, err := h.Svc.List(r.Context(), auth.UserID(r.Context()), false)
	if err != nil {
		httpx.Fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, list)
}

var errTooLarge = apperr.New(apperr.KindTooLarge, "File is larger than 5 MB")

// create takes multipart/form-data (field file, optional name) or JSON {"name","text"} for pasted text.
func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	var (
		res Resume
		err error
	)
	if mt, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type")); mt == "multipart/form-data" {
		var name string
		var data []byte
		name, data, err = readUpload(w, r)
		if err == nil {
			res, err = h.Svc.Upload(r.Context(), auth.UserID(r.Context()), name, data)
		}
	} else {
		var in struct{ Name, Text string }
		if err = httpx.Decode(w, r, &in); err == nil {
			res, err = h.Svc.Paste(r.Context(), auth.UserID(r.Context()), in.Name, in.Text)
		}
	}
	if err != nil {
		httpx.Fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, res)
}

// readUpload streams the multipart body in memory (never to disk) and returns the name and file bytes.
// The name defaults to the file name without its extension.
func readUpload(w http.ResponseWriter, r *http.Request) (string, []byte, error) {
	r.Body = http.MaxBytesReader(w, r.Body, MaxFileBytes+(1<<20))
	parts, err := r.MultipartReader()
	if err != nil {
		return "", nil, apperr.Invalid("invalid multipart body")
	}
	var name, fileName string
	var data []byte
	for {
		p, err := parts.NextPart()
		if errors.Is(err, io.EOF) {
			break
		}
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			return "", nil, errTooLarge
		}
		if err != nil {
			return "", nil, apperr.Invalid("invalid multipart body")
		}
		switch p.FormName() {
		case "file":
			fileName = p.FileName()
			data, err = io.ReadAll(io.LimitReader(p, MaxFileBytes+1))
			if errors.As(err, &tooBig) || len(data) > MaxFileBytes {
				return "", nil, errTooLarge
			}
		case "name":
			b, _ := io.ReadAll(io.LimitReader(p, 1024))
			name = string(b)
		default:
			continue
		}
		if err != nil {
			return "", nil, apperr.Invalid("invalid multipart body")
		}
	}
	if data == nil {
		return "", nil, apperr.Invalid("file is required")
	}
	if strings.TrimSpace(name) == "" {
		name = strings.TrimSpace(strings.TrimSuffix(filepath.Base(fileName), filepath.Ext(fileName)))
		if name == "" || name == "." || name == "/" {
			name = "Resume"
		}
		if r := []rune(name); len(r) > 200 {
			name = string(r[:200])
		}
	}
	return name, data, nil
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	res, err := h.Svc.Get(r.Context(), auth.UserID(r.Context()), r.PathValue("id"))
	if err != nil {
		httpx.Fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, res)
}

func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	if err := h.Svc.Delete(r.Context(), auth.UserID(r.Context()), r.PathValue("id")); err != nil {
		httpx.Fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) extract(w http.ResponseWriter, r *http.Request) {
	out, err := h.Svc.Extract(r.Context(), auth.UserID(r.Context()), r.PathValue("id"), ai.ChoiceFrom(r))
	if err != nil {
		httpx.Fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}
