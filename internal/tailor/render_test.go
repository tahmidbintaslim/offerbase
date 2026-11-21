package tailor

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ledongthuc/pdf"
	"github.com/offerbase/offerbase/internal/profile"
)

func sampleDoc() Doc {
	p := profile.Profile{FullName: "Zoë O’Brien", Location: "Leeds, UK",
		Links: []profile.Link{{Label: "GitHub", URL: "https://github.com/zoe"}}}
	return NewDoc(p, "zoe@example.com", Content{
		Summary: "Backend engineer – builds reliable Go services & APIs <fast>.",
		Experience: []Group{
			{Role: &Ref{ID: role1, Title: "Backend Engineer at Acme"}, Bullets: []Bullet{
				{Text: "Built payment APIs in Go serving 2 million users", EvidenceIDs: []string{role1}},
				{Text: "Rewrote the Postgres query layer, cutting p99 latency by 40% " + strings.Repeat("and more detail ", 12), EvidenceIDs: []string{ach1}},
			}},
			{Bullets: []Bullet{{Text: "Shipped an internal CLI used by every team", EvidenceIDs: []string{ach1}}}},
		},
		Skills:    []string{"Go", "PostgreSQL", "C++"},
		Education: []Ref{{ID: edu1, Title: "BSc Computer Science, University of Leeds"}},
	})
}

// PDFText extracts the plain text of a PDF (test helper shared with the handler tests' expectations).
func pdfText(t *testing.T, b []byte) string {
	t.Helper()
	r, err := pdf.NewReader(bytes.NewReader(b), int64(len(b)))
	if err != nil {
		t.Fatal(err)
	}
	rd, err := r.GetPlainText()
	if err != nil {
		t.Fatal(err)
	}
	out, _ := io.ReadAll(rd)
	return string(out)
}

func TestPDF(t *testing.T) {
	b, err := sampleDoc().PDF()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(b, []byte("%PDF")) {
		t.Fatalf("not a PDF: %q", b[:10])
	}
	text := pdfText(t, b)
	for _, want := range []string{"O’Brien", "zoe@example.com | Leeds, UK | https://github.com/zoe", "Summary", "Experience",
		"Backend Engineer at Acme", "•", "Built payment APIs in Go serving 2 million users", "Skills", "Go, PostgreSQL, C++",
		"Education", "University of Leeds", "–"} {
		if !strings.Contains(text, want) {
			t.Errorf("PDF text lacks %q:\n%s", want, text)
		}
	}
	save(t, "sample-tailored-resume.pdf", b)
}

func TestDOCX(t *testing.T) {
	b, err := sampleDoc().DOCX()
	if err != nil {
		t.Fatal(err)
	}
	zr, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if err != nil {
		t.Fatal(err)
	}
	parts := map[string]string{}
	for _, f := range zr.File {
		rc, _ := f.Open()
		data, _ := io.ReadAll(rc)
		rc.Close()
		parts[f.Name] = string(data)
		if err := xml.Unmarshal(data, new(struct{})); err != nil { // every part is well-formed XML
			t.Errorf("%s: %v", f.Name, err)
		}
	}
	if zr.File[0].Name != "[Content_Types].xml" {
		t.Errorf("first part: %s", zr.File[0].Name)
	}
	doc := parts["word/document.xml"]
	for _, want := range []string{"• Built payment APIs in Go serving 2 million users", "Zoë O’Brien", "APIs &lt;fast&gt;",
		`w:pStyle w:val="Heading1"`, "Go, PostgreSQL, C++", "Shipped an internal CLI"} {
		if !strings.Contains(doc, want) {
			t.Errorf("document.xml lacks %q", want)
		}
	}
	if !strings.Contains(parts["word/styles.xml"], `w:styleId="Heading1"`) || !strings.Contains(parts["word/styles.xml"], `w:styleId="Normal"`) {
		t.Error("styles.xml lacks Heading1/Normal")
	}
	for _, banned := range []string{"<w:tbl", "<w:txbxContent", "<w:headerReference", "<w:drawing"} {
		if strings.Contains(doc, banned) {
			t.Errorf("document.xml has %s (not ATS-safe)", banned)
		}
	}
	path := save(t, "sample-tailored-resume.docx", b)

	// Smoke test: LibreOffice must be able to open it, when installed.
	soffice, err := exec.LookPath("soffice")
	if err != nil {
		t.Log("soffice not installed; skipping conversion smoke test")
		return
	}
	if path == "" {
		path = filepath.Join(t.TempDir(), "r.docx")
		os.WriteFile(path, b, 0o600)
	}
	out := t.TempDir()
	cmd := exec.Command(soffice, "--headless", "-env:UserInstallation=file://"+t.TempDir(), "--convert-to", "txt:Text", "--outdir", out, path)
	if msg, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("soffice: %v %s", err, msg)
	}
	txt, err := os.ReadFile(filepath.Join(out, strings.TrimSuffix(filepath.Base(path), ".docx")+".txt"))
	if err != nil || !strings.Contains(string(txt), "Built payment APIs in Go serving 2 million users") {
		t.Fatalf("LibreOffice conversion: %v %q", err, txt)
	}
}

// save writes b into $TAILOR_SAMPLE_DIR (when set) for manual inspection and returns the path.
func save(t *testing.T, name string, b []byte) string {
	dir := os.Getenv("TAILOR_SAMPLE_DIR")
	if dir == "" {
		return ""
	}
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, b, 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestFileName(t *testing.T) {
	if got := fileName(`Ada Lovelace - Eng/Ops: "Lead"?`); got != "Ada Lovelace - EngOps Lead" {
		t.Fatalf("fileName: %q", got)
	}
}
