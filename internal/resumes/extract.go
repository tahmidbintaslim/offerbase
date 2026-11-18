package resumes

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"regexp"
	"strings"
	"unicode"

	"github.com/ledongthuc/pdf"
	"github.com/offerbase/offerbase/internal/apperr"
)

const (
	MaxFileBytes   = 5 << 20
	MaxTextChars   = 100000
	minPDFChars    = 200
	maxZipEntries  = 1000
	maxDocXMLBytes = 20 << 20 // uncompressed word/document.xml; real resumes are far below this
	maxPDFPages    = 50
)

var (
	errUnsupported = apperr.New(apperr.KindUnsupported, "Upload a PDF or Word (.docx) file")
	errScan        = apperr.New(apperr.KindUnprocessable, "We couldn't read text from this PDF (it may be a scan). Paste the text instead.")
)

// fileText sniffs data by magic bytes (never the client's content type) and returns its text and source.
func fileText(data []byte) (text, source string, err error) {
	switch {
	case bytes.HasPrefix(data, []byte("%PDF-")):
		t, err := pdfText(data)
		if err != nil {
			return "", "", err
		}
		t = normalize(t)
		if len([]rune(t)) < minPDFChars {
			return "", "", errScan
		}
		if isLinkedIn(t) {
			return t, "linkedin_pdf", nil
		}
		return t, "pdf", nil
	case bytes.HasPrefix(data, []byte("PK\x03\x04")):
		t, err := docxText(data)
		if err != nil {
			return "", "", err
		}
		return normalize(t), "docx", nil
	}
	return "", "", errUnsupported
}

// pdfText extracts page text. The parser panics on some malformed files, so panics become a 422.
// shortcut: a single flate bomb inside one content stream is not bounded (5 MB input, page and text caps only);
// move extraction to a subprocess with a memory limit if this is abused.
func pdfText(data []byte) (text string, err error) {
	defer func() {
		if recover() != nil {
			text, err = "", errScan
		}
	}()
	r, err := pdf.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return "", errScan
	}
	var b strings.Builder
	fonts := map[string]*pdf.Font{}
	for i := 1; i <= min(r.NumPage(), maxPDFPages); i++ {
		p := r.Page(i)
		if p.V.IsNull() {
			continue
		}
		for _, name := range p.Fonts() {
			if _, ok := fonts[name]; !ok {
				f := p.Font(name)
				fonts[name] = &f
			}
		}
		t, err := p.GetPlainText(fonts)
		if err != nil {
			return "", errScan
		}
		b.WriteString(t)
		b.WriteString("\n")
		if b.Len() > 4*MaxTextChars {
			break
		}
	}
	return b.String(), nil
}

const wordNS = "http://schemas.openxmlformats.org/wordprocessingml/2006/main"

// docxText reads paragraphs (w:p), runs (w:t), tabs and breaks from word/document.xml, with zip-bomb limits.
func docxText(data []byte) (string, error) {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil || len(zr.File) > maxZipEntries {
		return "", errUnsupported
	}
	var doc *zip.File
	for _, f := range zr.File {
		if f.Name == "word/document.xml" {
			doc = f
		}
	}
	if doc == nil {
		return "", errUnsupported // a zip, but not a Word document
	}
	tooBig := apperr.New(apperr.KindUnprocessable, "This Word file is too large to read")
	if doc.UncompressedSize64 > maxDocXMLBytes {
		return "", tooBig
	}
	rc, err := doc.Open()
	if err != nil {
		return "", apperr.New(apperr.KindUnprocessable, "We couldn't read this Word file")
	}
	defer rc.Close()
	raw, err := io.ReadAll(io.LimitReader(rc, maxDocXMLBytes+1)) // the declared size can lie
	if err != nil {
		return "", apperr.New(apperr.KindUnprocessable, "We couldn't read this Word file")
	}
	if len(raw) > maxDocXMLBytes {
		return "", tooBig
	}
	var b strings.Builder
	dec := xml.NewDecoder(bytes.NewReader(raw))
	inText := false
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", apperr.New(apperr.KindUnprocessable, "We couldn't read this Word file")
		}
		switch t := tok.(type) {
		case xml.StartElement:
			if t.Name.Space != wordNS {
				continue
			}
			switch t.Name.Local {
			case "t":
				inText = true
			case "tab":
				b.WriteString("\t")
			case "br", "cr":
				b.WriteString("\n")
			}
		case xml.EndElement:
			if t.Name.Space == wordNS && t.Name.Local == "t" {
				inText = false
			} else if t.Name.Space == wordNS && t.Name.Local == "p" {
				b.WriteString("\n")
			}
		case xml.CharData:
			if inText {
				b.Write(t)
			}
		}
	}
	return b.String(), nil
}

var blankLines = regexp.MustCompile(`\n{3,}`)

// normalize collapses spaces and tabs within lines, trims lines, keeps line breaks (at most one blank line)
// and drops control characters (Postgres rejects NUL).
func normalize(s string) string {
	s = strings.ReplaceAll(strings.ReplaceAll(s, "\r\n", "\n"), "\r", "\n")
	lines := strings.Split(s, "\n")
	for i, l := range lines {
		l = strings.Map(func(r rune) rune {
			if r == '\t' || unicode.IsSpace(r) {
				return ' '
			}
			if unicode.IsControl(r) || r == unicode.ReplacementChar {
				return -1
			}
			return r
		}, l)
		lines[i] = strings.Join(strings.Fields(l), " ")
	}
	return strings.TrimSpace(blankLines.ReplaceAllString(strings.Join(lines, "\n"), "\n\n"))
}

// isLinkedIn recognises LinkedIn's "Save to PDF" profile export by its profile URL and section headings.
func isLinkedIn(text string) bool {
	return strings.Contains(strings.ToLower(text), "linkedin.com/in/") &&
		hasLine(text, "Experience") && hasLine(text, "Top Skills")
}

func hasLine(text, heading string) bool {
	for _, l := range strings.Split(text, "\n") {
		if strings.TrimSpace(l) == heading {
			return true
		}
	}
	return false
}

// tooLong is the shared length error for pasted and extracted text.
func tooLong() error {
	return apperr.Invalid(fmt.Sprintf("Resume text must be at most %d characters", MaxTextChars))
}
