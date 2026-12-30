package jobimport

import (
	"context"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/offerbase/offerbase/internal/apperr"
	"github.com/offerbase/offerbase/internal/auth"
	"github.com/offerbase/offerbase/internal/httpx"
	"github.com/offerbase/offerbase/internal/jobs"
	"github.com/offerbase/offerbase/internal/lang"
	"golang.org/x/net/publicsuffix"
)

// Importer fetches a posting and saves it through jobs.Service. Zero values use the public defaults.
type Importer struct {
	Jobs   *jobs.Service
	Client *http.Client // nil: NewClient(PublicOnly)
	// ATS API base URLs, overridable in tests.
	GreenhouseAPI, LeverAPI, AshbyAPI string
}

func or(s, def string) string {
	if s == "" {
		return def
	}
	return s
}

var (
	digits = regexp.MustCompile(`^[0-9]+$`)
	slug   = regexp.MustCompile(`^[A-Za-z0-9._-]+$`)
)

// Import fetches the posting at raw and creates a job for ownerID. A URL the owner already saved returns
// that job with created=false.
func (im *Importer) Import(ctx context.Context, ownerID, raw string) (jobs.Job, bool, error) {
	raw = strings.TrimSpace(raw)
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" || u.User != nil ||
		(u.Port() != "" && u.Port() != "80" && u.Port() != "443") || len(raw) > 2000 {
		return jobs.Job{}, false, apperr.Invalid("url must be an http(s) link to a job posting")
	}
	if denied(u.Hostname()) {
		return jobs.Job{}, false, errDeniedSite
	}
	j, err := im.extract(ctx, u)
	if err != nil {
		return jobs.Job{}, false, err
	}
	j.Title, j.Description = clip(j.Title, 200), clip(j.Description, 100000)
	if j.Title == "" || utf8.RuneCountInString(j.Description) < 100 {
		return jobs.Job{}, false, errNoPosting
	}
	if !lang.IsEnglish(j.Title + "\n" + j.Description) {
		return jobs.Job{}, false, apperr.New(apperr.KindUnprocessable, lang.Message)
	}
	j.URL = raw
	j.Company = clip(or(j.Company, strings.TrimPrefix(u.Hostname(), "www.")), 200)
	j.Location = clip(j.Location, 200)
	if utf8.RuneCountInString(j.SalaryCurrency) != 3 || (j.SalaryMin != nil && j.SalaryMax != nil && *j.SalaryMax < *j.SalaryMin) {
		j.SalaryMin, j.SalaryMax, j.SalaryCurrency = nil, nil, ""
	}
	if j.SalaryMin == nil && j.SalaryMax == nil {
		j.SalaryCurrency = ""
	}
	return im.Jobs.Capture(ctx, ownerID, j)
}

// extract reads the posting from the ATS's public API when the URL is a known ATS page, else from the HTML.
func (im *Importer) extract(ctx context.Context, u *url.URL) (jobs.Job, error) {
	c := im.Client
	if c == nil {
		c = NewClient(PublicOnly)
	}
	host := strings.ToLower(u.Hostname())
	seg := strings.Split(strings.Trim(u.Path, "/"), "/")
	api := func(endpoint string, parse func([]byte) (jobs.Job, bool)) (jobs.Job, error) {
		body, _, err := get(ctx, c, endpoint)
		if err != nil {
			return jobs.Job{}, err
		}
		j, ok := parse(body)
		if !ok {
			return jobs.Job{}, errNoPosting
		}
		j.Source = "ats"
		return j, nil
	}
	switch {
	case host == "boards.greenhouse.io" || host == "job-boards.greenhouse.io":
		board, id := "", ""
		if len(seg) >= 3 && seg[1] == "jobs" {
			board, id = seg[0], seg[2]
		} else if u.Path == "/embed/job_app" {
			board, id = u.Query().Get("for"), u.Query().Get("token")
		}
		if slug.MatchString(board) && digits.MatchString(id) {
			return api(or(im.GreenhouseAPI, "https://boards-api.greenhouse.io")+"/v1/boards/"+board+"/jobs/"+id+"?pay_transparency=true",
				fromGreenhouse)
		}
	// shortcut: EU-hosted boards (jobs.eu.lever.co, job-boards.eu.greenhouse.io) fall through to HTML; add their API hosts if users need them.
	case host == "jobs.lever.co":
		if len(seg) >= 2 && slug.MatchString(seg[0]) && slug.MatchString(seg[1]) {
			return api(or(im.LeverAPI, "https://api.lever.co")+"/v0/postings/"+seg[0]+"/"+seg[1],
				func(b []byte) (jobs.Job, bool) { return fromLever(b, slugName(seg[0])) })
		}
	case host == "jobs.ashbyhq.com":
		if len(seg) >= 2 && slug.MatchString(seg[0]) && slug.MatchString(seg[1]) {
			// Ashby's public API lists the whole board (no single-posting endpoint), which can exceed the size
			// limit on big boards; the posting page carries JSON-LD, so fall back to it.
			if j, err := api(or(im.AshbyAPI, "https://api.ashbyhq.com")+"/posting-api/job-board/"+seg[0]+"?includeCompensation=true",
				func(b []byte) (jobs.Job, bool) { return fromAshby(b, slugName(seg[0]), seg[1]) }); err == nil {
				return j, nil
			}
		}
	case digits.MatchString(u.Query().Get("gh_jid")):
		// Greenhouse embedded in the company's own site. The board is nearly always named after the domain; job ids
		// belong to one board, so a wrong guess is a 404 and the page itself is read instead.
		if d, err := publicsuffix.EffectiveTLDPlusOne(host); err == nil {
			board, _, _ := strings.Cut(d, ".")
			if j, err := api(or(im.GreenhouseAPI, "https://boards-api.greenhouse.io")+"/v1/boards/"+board+"/jobs/"+u.Query().Get("gh_jid")+"?pay_transparency=true",
				fromGreenhouse); err == nil {
				return j, nil
			}
		}
	}
	body, ctype, err := get(ctx, c, u.String())
	if err != nil {
		return jobs.Job{}, err
	}
	if ctype != "" && !strings.Contains(ctype, "html") {
		return jobs.Job{}, errNoPosting
	}
	j, ok := fromHTML(body, u)
	if !ok {
		return jobs.Job{}, errNoPosting
	}
	j.Source = "manual"
	return j, nil
}

type Handler struct{ Imp *Importer }

func (h *Handler) Register(r *httpx.Router, require func(http.Handler) http.Handler) {
	r.Handle("POST /api/jobs/import", require(http.HandlerFunc(h.importJob)))
}

func (h *Handler) importJob(w http.ResponseWriter, r *http.Request) {
	var in struct {
		URL string `json:"url"`
	}
	if err := httpx.Decode(w, r, &in); err != nil {
		httpx.Fail(w, r, err)
		return
	}
	// The fetch has its own 15s limit; this bounds the whole request including the save.
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	j, created, err := h.Imp.Import(ctx, auth.UserID(r.Context()), in.URL)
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
