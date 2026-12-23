package resumes_test

import (
	"archive/zip"
	"bytes"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/offerbase/offerbase/internal/ai"
	"github.com/offerbase/offerbase/internal/apitest"
	"github.com/offerbase/offerbase/internal/evidence"
	"github.com/offerbase/offerbase/internal/httpx"
	"github.com/offerbase/offerbase/internal/jobs"
	"github.com/offerbase/offerbase/internal/modtest"
	"github.com/offerbase/offerbase/internal/resumes"
)

var resumeLines = []string{
	"Ada Example",
	"Senior Software Engineer",
	"Experience",
	"Senior Software Engineer at Acme Payments, 2019 - 2023",
	"I led the team that built the payments API in Go and PostgreSQL.",
	"We cut checkout latency by 40% for all of our customers.",
	"Projects",
	"Open source contributor to a Go library for parsing invoices.",
	"Education",
	"BSc Computer Science, University of Leeds, 2015",
	"Skills: Go, PostgreSQL, Kubernetes, and building teams that ship.",
}

// makePDF writes a minimal valid one-page PDF with one Helvetica text object per line.
func makePDF(lines []string) []byte {
	var content strings.Builder
	for i, l := range lines {
		l = strings.NewReplacer(`\`, `\\`, "(", `\(`, ")", `\)`).Replace(l)
		fmt.Fprintf(&content, "BT /F1 10 Tf 50 %d Td (%s) Tj ET\n", 750-14*i, l)
	}
	objs := []string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Resources << /Font << /F1 4 0 R >> >> /Contents 5 0 R >>",
		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >>",
		fmt.Sprintf("<< /Length %d >>\nstream\n%sendstream", content.Len(), content.String()),
	}
	var b bytes.Buffer
	b.WriteString("%PDF-1.4\n")
	offsets := make([]int, len(objs))
	for i, o := range objs {
		offsets[i] = b.Len()
		fmt.Fprintf(&b, "%d 0 obj\n%s\nendobj\n", i+1, o)
	}
	xref := b.Len()
	fmt.Fprintf(&b, "xref\n0 %d\n0000000000 65535 f \n", len(objs)+1)
	for _, off := range offsets {
		fmt.Fprintf(&b, "%010d 00000 n \n", off)
	}
	fmt.Fprintf(&b, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(objs)+1, xref)
	return b.Bytes()
}

// makeDOCX builds a minimal Word file: one w:p per line, with a tab and a line break in the first one.
func makeDOCX(t *testing.T, lines []string) []byte {
	var body strings.Builder
	for i, l := range lines {
		if i == 0 {
			fmt.Fprintf(&body, `<w:p><w:r><w:t>%s</w:t><w:tab/><w:t>Resume</w:t><w:br/><w:t xml:space="preserve">  London  </w:t></w:r></w:p>`, l)
			continue
		}
		fmt.Fprintf(&body, `<w:p><w:r><w:t>%s</w:t></w:r></w:p>`, strings.ReplaceAll(l, "&", "&amp;"))
	}
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, data := range map[string]string{
		"[Content_Types].xml": `<?xml version="1.0"?><Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"/>`,
		"word/document.xml": `<?xml version="1.0" encoding="UTF-8"?><w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:body>` +
			body.String() + `</w:body></w:document>`,
	} {
		f, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		io.WriteString(f, data)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// fakeAI is a Workers AI-shaped endpoint returning answer.
type fakeAI struct {
	answer string
	calls  atomic.Int32
}

func (p *fakeAI) start(t *testing.T) string {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p.calls.Add(1)
		io.WriteString(w, `{"success":true,"result":{"response":`+p.answer+`}}`)
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

func setup(t *testing.T, cfg ai.Config) *modtest.Env {
	return modtest.Setup(t, func(pool *pgxpool.Pool, r *httpx.Router, req func(http.Handler) http.Handler) {
		es := &evidence.Service{Pool: pool}
		(&evidence.Handler{Svc: es}).Register(r, req)
		as := &ai.Service{Pool: pool, Jobs: &jobs.Service{Pool: pool}, Evidence: es, Cfg: cfg}
		(&resumes.Handler{Svc: &resumes.Service{Pool: pool, Evidence: es, AI: as}}).Register(r, req)
	})
}

func upload(t *testing.T, e *modtest.Env, c *http.Cookie, fileName string, data []byte, name string) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	if name != "" {
		mw.WriteField("name", name)
	}
	f, _ := mw.CreateFormFile("file", fileName)
	f.Write(data)
	mw.Close()
	r := httptest.NewRequest("POST", "/api/resumes", &buf)
	r.Header.Set("Content-Type", mw.FormDataContentType())
	r.Header.Set("X-Offerbase-Client", "test")
	r.AddCookie(c)
	w := httptest.NewRecorder()
	e.H.ServeHTTP(w, r)
	return w
}

func decode(t *testing.T, w *httptest.ResponseRecorder) resumes.Resume {
	t.Helper()
	var res resumes.Resume
	if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
		t.Fatalf("decode %s: %v", w.Body, err)
	}
	return res
}

func TestUploadFormats(t *testing.T) {
	e := setup(t, ai.Config{})

	w := upload(t, e, e.CookA, "ada-cv.pdf", makePDF(resumeLines), "")
	res := decode(t, w)
	if w.Code != 201 || res.Source != "pdf" || res.Name != "ada-cv" ||
		!strings.Contains(res.Text, "Senior Software Engineer at Acme Payments, 2019 - 2023\nI led the team") {
		t.Fatalf("pdf: %d %s", w.Code, w.Body)
	}

	w = upload(t, e, e.CookA, "cv.docx", makeDOCX(t, resumeLines), "My Word resume")
	res = decode(t, w)
	if w.Code != 201 || res.Source != "docx" || res.Name != "My Word resume" ||
		!strings.HasPrefix(res.Text, "Ada Example Resume\nLondon\nSenior Software Engineer\n") || !strings.Contains(res.Text, "University of Leeds") {
		t.Fatalf("docx: %d %s", w.Code, w.Body)
	}

	linkedin := append([]string{"Contact", "www.linkedin.com/in/ada-example (LinkedIn)", "Top Skills", "Go", "PostgreSQL"}, resumeLines...)
	w = upload(t, e, e.CookA, "Profile.pdf", makePDF(linkedin), "")
	if res = decode(t, w); w.Code != 201 || res.Source != "linkedin_pdf" {
		t.Fatalf("linkedin: %d %s", w.Code, w.Body)
	}

	w = apitest.Do(t, e.H, "POST", "/api/resumes", map[string]string{"name": " Pasted ", "text": strings.Join(resumeLines, "\r\n\r\n\r\n")}, e.CookA)
	if res = decode(t, w); w.Code != 201 || res.Source != "text" || res.Name != "Pasted" || !strings.HasPrefix(res.Text, "Ada Example\n\nSenior") {
		t.Fatalf("paste: %d %s", w.Code, w.Body)
	}

	var list []resumes.Resume
	json.Unmarshal(apitest.Do(t, e.H, "GET", "/api/resumes", nil, e.CookA).Body.Bytes(), &list)
	if len(list) != 4 || list[0].Name != "Pasted" || list[0].Text != "" {
		t.Fatalf("list: %+v", list)
	}
	if w := apitest.Do(t, e.H, "GET", "/api/resumes/"+res.ID, nil, e.CookA); w.Code != 200 || !strings.Contains(w.Body.String(), "University of Leeds") {
		t.Fatalf("get: %d %s", w.Code, w.Body)
	}
}

func TestUploadRejects(t *testing.T) {
	e := setup(t, ai.Config{})
	random := make([]byte, 4096)
	rand.Read(random)
	big := append([]byte("%PDF-1.4\n"), make([]byte, 6<<20)...)
	var zipNoDoc bytes.Buffer
	zw := zip.NewWriter(&zipNoDoc)
	f, _ := zw.Create("hello.txt")
	io.WriteString(f, "hi")
	zw.Close()
	german := []string{"Erfahrung", "Ich habe als Softwareentwickler bei der Firma Beispiel gearbeitet und dort viele Projekte geleitet.",
		"Wir haben die Zahlungsplattform mit Go und PostgreSQL gebaut, und ich war für das Team verantwortlich.",
		"Ausbildung: Studium der Informatik an der Universität München, mit Abschluss im Jahr 2015."}
	for _, tc := range []struct {
		name, file string
		data       []byte
		code       int
		msg        string
	}{
		{"random bytes", "cv.pdf", random, 415, "Upload a PDF or Word"},
		{"zip without document", "cv.docx", zipNoDoc.Bytes(), 415, "Upload a PDF or Word"},
		{"scanned pdf", "scan.pdf", makePDF(nil), 422, "may be a scan"},
		{"short pdf", "short.pdf", makePDF([]string{"Ada Example"}), 422, "may be a scan"},
		{"broken pdf", "broken.pdf", []byte("%PDF-1.4\nnot really a pdf"), 422, "may be a scan"},
		{"6 MB", "big.pdf", big, 413, "5 MB"},
		{"german pdf", "de.pdf", makePDF(german), 422, "English only"},
		{"german docx", "de.docx", makeDOCX(t, german), 422, "English only"},
	} {
		if w := upload(t, e, e.CookA, tc.file, tc.data, ""); w.Code != tc.code || !strings.Contains(w.Body.String(), tc.msg) {
			t.Errorf("%s: %d %s", tc.name, w.Code, w.Body)
		}
	}
	for name, body := range map[string]any{
		"empty text":   map[string]string{"name": "x", "text": "  "},
		"no name":      map[string]string{"name": "", "text": "Go developer"},
		"too long":     map[string]string{"name": "x", "text": strings.Repeat("the work ", 12000)},
		"unknown key":  map[string]string{"name": "x", "text": "Go", "source": "pdf"},
		"invalid json": "nope",
	} {
		if w := apitest.Do(t, e.H, "POST", "/api/resumes", body, e.CookA); w.Code != 400 {
			t.Errorf("%s: %d %s", name, w.Code, w.Body)
		}
	}
	if w := apitest.Do(t, e.H, "POST", "/api/resumes", map[string]string{"name": "de", "text": strings.Join(german, "\n")}, e.CookA); w.Code != 422 {
		t.Errorf("german paste: %d %s", w.Code, w.Body)
	}
	var list []resumes.Resume
	json.Unmarshal(apitest.Do(t, e.H, "GET", "/api/resumes", nil, e.CookA).Body.Bytes(), &list)
	if len(list) != 0 {
		t.Fatalf("rejected uploads were stored: %+v", list)
	}
}

func paste(t *testing.T, e *modtest.Env, c *http.Cookie) string {
	t.Helper()
	w := apitest.Do(t, e.H, "POST", "/api/resumes", map[string]string{"name": "Main", "text": strings.Join(resumeLines, "\n")}, c)
	if w.Code != 201 {
		t.Fatalf("paste: %d %s", w.Code, w.Body)
	}
	return decode(t, w).ID
}

func extract(t *testing.T, e *modtest.Env, id string, c *http.Cookie, hdr map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequest("POST", "/api/resumes/"+id+"/extract", nil)
	r.Header.Set("X-Offerbase-Client", "test")
	for k, v := range hdr {
		r.Header.Set(k, v)
	}
	r.AddCookie(c)
	w := httptest.NewRecorder()
	e.H.ServeHTTP(w, r)
	return w
}

func TestOwnerIsolation(t *testing.T) {
	p := &fakeAI{answer: `{"items":[]}`}
	e := setup(t, ai.Config{CFAccountID: "a", CFToken: "t", DailyLimit: 5, CFBaseURL: p.start(t)})
	id := paste(t, e, e.CookA)
	if w := apitest.Do(t, e.H, "GET", "/api/resumes/"+id, nil, e.CookB); w.Code != 404 {
		t.Errorf("B get: %d", w.Code)
	}
	if w := extract(t, e, id, e.CookB, nil); w.Code != 404 {
		t.Errorf("B extract: %d %s", w.Code, w.Body)
	}
	if w := apitest.Do(t, e.H, "DELETE", "/api/resumes/"+id, nil, e.CookB); w.Code != 404 {
		t.Errorf("B delete: %d", w.Code)
	}
	var list []resumes.Resume
	json.Unmarshal(apitest.Do(t, e.H, "GET", "/api/resumes", nil, e.CookB).Body.Bytes(), &list)
	if len(list) != 0 {
		t.Errorf("B list: %+v", list)
	}
	if p.calls.Load() != 0 {
		t.Errorf("provider called for another owner's resume")
	}
	if w := apitest.Do(t, e.H, "GET", "/api/resumes/not-a-uuid", nil, e.CookA); w.Code != 404 {
		t.Errorf("bad id: %d", w.Code)
	}
	if w := apitest.Do(t, e.H, "DELETE", "/api/resumes/"+id, nil, e.CookA); w.Code != 204 {
		t.Errorf("A delete: %d", w.Code)
	}
	if w := apitest.Do(t, e.H, "GET", "/api/resumes/"+id, nil, e.CookA); w.Code != 404 {
		t.Errorf("after delete: %d", w.Code)
	}
}

func TestExtract(t *testing.T) {
	p := &fakeAI{}
	e := setup(t, ai.Config{CFAccountID: "a", CFToken: "t", DailyLimit: 1, CFBaseURL: p.start(t)})
	id := paste(t, e, e.CookA)
	p.answer = `{"items":[
		{"kind":"role","title":"Senior Software Engineer at Acme Payments","body":"2019 - 2023. Led the payments API team."},
		{"kind":"achievement","title":"Cut checkout latency","body":"By 40% for all customers.","role":"senior software engineer at acme payments"},
		{"kind":"skill","title":"Go","body":""},
		{"kind":"education","title":"BSc Computer Science, University of Leeds","body":"2015"},
		{"kind":"role","title":"Staff Engineer at Google","body":"Invented employer"},
		{"kind":"achievement","title":"Cut checkout latency","body":"By 75% (invented number)"},
		{"kind":"skill","title":"Rust and Haskell","body":""},
		{"kind":"story","title":"Go","body":"story is not an import kind"},
		{"kind":"hobby","title":"Go","body":""},
		{"kind":"skill","title":"","body":""}]}`
	w := extract(t, e, id, e.CookA, nil)
	var out resumes.ExtractResult
	json.Unmarshal(w.Body.Bytes(), &out)
	if w.Code != 200 || len(out.Created) != 4 || out.Skipped != 6 {
		t.Fatalf("extract: %d %s", w.Code, w.Body)
	}
	roleID := ""
	for _, it := range out.Created {
		if it.Verified || it.Source != "resume_import" || it.Details["resume_id"] != id || it.Details["role"] != nil {
			t.Errorf("created item must be unverified resume_import with its resume id: %+v", it)
		}
		if it.Kind == "role" {
			roleID = it.ID
		}
	}
	for _, it := range out.Created {
		if it.Kind == "achievement" && (it.ParentID == nil || *it.ParentID != roleID) {
			t.Errorf("achievement must be linked to its job: parent %v, role %s", it.ParentID, roleID)
		}
	}
	var unverified []evidence.Item
	json.Unmarshal(apitest.Do(t, e.H, "GET", "/api/evidence", nil, e.CookA).Body.Bytes(), &unverified)
	if len(unverified) != 4 {
		t.Fatalf("stored evidence: %+v", unverified)
	}

	if w := extract(t, e, id, e.CookA, nil); w.Code != 429 {
		t.Fatalf("builtin cap must count extract: %d %s", w.Code, w.Body)
	}
	if n := p.calls.Load(); n != 1 {
		t.Fatalf("provider calls %d, want 1", n)
	}
	if w := extract(t, e, id, e.CookA, map[string]string{"X-AI-Provider": "openai"}); w.Code != 400 {
		t.Fatalf("BYO without key: %d %s", w.Code, w.Body)
	}
	p.answer = `"not json"`
	e2 := setup(t, ai.Config{CFAccountID: "a", CFToken: "t", DailyLimit: 5, CFBaseURL: p.start(t)})
	if w := extract(t, e2, paste(t, e2, e2.CookA), e2.CookA, nil); w.Code != 502 {
		t.Fatalf("unreadable answer: %d %s", w.Code, w.Body)
	}
}

func TestGroundCapsItems(t *testing.T) {
	items := make([]evidence.Item, 70)
	for i := range items {
		items[i] = evidence.Item{Kind: "skill", Title: "PostgreSQL"}
	}
	items = append(items, evidence.Item{Kind: "skill", Title: strings.Repeat("Go ", 100)}, evidence.Item{Kind: "skill", Title: "Go", Body: strings.Repeat("x", 2001)})
	keep, skipped := resumes.Ground(items, "Go and PostgreSQL")
	if len(keep) != 60 || skipped != 12 {
		t.Fatalf("keep %d skipped %d", len(keep), skipped)
	}
}

func TestUnreadableExtractIsNotCounted(t *testing.T) {
	p := &fakeAI{answer: `"nope"`}
	e := setup(t, ai.Config{CFAccountID: "a", CFToken: "t", DailyLimit: 1, CFBaseURL: p.start(t)})
	id := paste(t, e, e.CookA)
	if w := extract(t, e, id, e.CookA, nil); w.Code != 502 {
		t.Fatalf("unreadable answer: %d %s", w.Code, w.Body)
	}
	p.answer = `{"items":[]}`
	if w := extract(t, e, id, e.CookA, nil); w.Code != 200 {
		t.Fatalf("an unreadable answer must not use the daily allowance: %d %s", w.Code, w.Body)
	}
}
