package tailor

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"strings"
	"text/template"

	"github.com/go-pdf/fpdf"
	"github.com/offerbase/offerbase/internal/profile"
)

// Doc is what an exported resume shows, in order: one column, real text, plain section headings (ATS-safe).
type Doc struct {
	Name    string
	Contact string // email, location and links joined with " | "
	Content Content
}

// NewDoc builds the export header from the profile and the account email.
func NewDoc(p profile.Profile, email string, c Content) Doc {
	parts := []string{}
	for _, v := range []string{email, p.Location} {
		if v = strings.TrimSpace(v); v != "" {
			parts = append(parts, v)
		}
	}
	for _, l := range p.Links {
		parts = append(parts, l.URL)
	}
	name := strings.TrimSpace(p.FullName)
	if name == "" {
		name = "Resume"
	}
	return Doc{Name: name, Contact: strings.Join(parts, " | "), Content: c}
}

// section is one heading and its paragraphs; bullet paragraphs are drawn with a hanging "• ".
type para struct {
	Text   string
	Bold   bool
	Bullet bool
}

type section struct {
	Heading string
	Paras   []para
}

func (d Doc) sections() []section {
	var out []section
	c := d.Content
	if c.Summary != "" {
		out = append(out, section{"Summary", []para{{Text: c.Summary}}})
	}
	if len(c.Experience) > 0 {
		s := section{Heading: "Experience"}
		for _, g := range c.Experience {
			if g.Role != nil {
				s.Paras = append(s.Paras, para{Text: g.Role.Title, Bold: true})
			}
			for _, b := range g.Bullets {
				s.Paras = append(s.Paras, para{Text: b.Text, Bullet: true})
			}
		}
		out = append(out, s)
	}
	if len(c.Skills) > 0 {
		out = append(out, section{"Skills", []para{{Text: strings.Join(c.Skills, ", ")}}})
	}
	if len(c.Education) > 0 {
		s := section{Heading: "Education"}
		for _, e := range c.Education {
			s.Paras = append(s.Paras, para{Text: e.Title})
		}
		out = append(out, s)
	}
	return out
}

// PDF renders d with a core font (Helvetica, cp1252: covers é, –, ’, • and other common Latin characters;
// anything else prints as '.'), A4 with 20 mm margins so it also prints on Letter.
func (d Doc) PDF() ([]byte, error) {
	const margin, lh = 20.0, 5.5
	pdf := fpdf.New("P", "mm", "A4", "")
	pdf.SetMargins(margin, margin, margin)
	pdf.SetAutoPageBreak(true, margin)
	pdf.SetTitle(d.Name, true)
	tr := pdf.UnicodeTranslatorFromDescriptor("")
	pdf.AddPage()
	pdf.SetFont("Helvetica", "B", 18)
	pdf.MultiCell(0, 9, tr(d.Name), "", "L", false)
	if d.Contact != "" {
		pdf.SetFont("Helvetica", "", 10)
		pdf.MultiCell(0, lh, tr(d.Contact), "", "L", false)
	}
	for _, s := range d.sections() {
		pdf.Ln(4)
		pdf.SetFont("Helvetica", "B", 13)
		pdf.MultiCell(0, 7, tr(s.Heading), "", "L", false)
		for _, p := range s.Paras {
			style := ""
			if p.Bold {
				style = "B"
				pdf.Ln(1.5)
			}
			pdf.SetFont("Helvetica", style, 10.5)
			if p.Bullet {
				pdf.CellFormat(5, lh, tr("•"), "", 0, "L", false, 0, "")
				pdf.SetLeftMargin(margin + 5) // hanging indent for wrapped lines
				pdf.MultiCell(0, lh, tr(p.Text), "", "L", false)
				pdf.SetLeftMargin(margin)
				pdf.SetX(margin)
			} else {
				pdf.MultiCell(0, lh, tr(p.Text), "", "L", false)
			}
		}
	}
	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, fmt.Errorf("render pdf: %w", err)
	}
	return buf.Bytes(), nil
}

var docxTmpl = template.Must(template.New("document.xml").Funcs(template.FuncMap{"x": func(s string) string {
	var b strings.Builder
	xml.EscapeText(&b, []byte(s))
	return b.String()
}}).Parse(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:body>
<w:p><w:pPr><w:pStyle w:val="Title"/></w:pPr><w:r><w:t xml:space="preserve">{{x .Name}}</w:t></w:r></w:p>
{{if .Contact}}<w:p><w:r><w:t xml:space="preserve">{{x .Contact}}</w:t></w:r></w:p>
{{end}}{{range .Sections}}<w:p><w:pPr><w:pStyle w:val="Heading1"/></w:pPr><w:r><w:t xml:space="preserve">{{x .Heading}}</w:t></w:r></w:p>
{{range .Paras}}<w:p>{{if .Bullet}}<w:pPr><w:ind w:left="360" w:hanging="360"/></w:pPr>{{end}}<w:r>{{if .Bold}}<w:rPr><w:b/></w:rPr>{{end}}<w:t xml:space="preserve">{{if .Bullet}}• {{end}}{{x .Text}}</w:t></w:r></w:p>
{{end}}{{end}}<w:sectPr><w:pgSz w:w="11906" w:h="16838"/><w:pgMar w:top="1134" w:right="1134" w:bottom="1134" w:left="1134" w:header="0" w:footer="0" w:gutter="0"/></w:sectPr>
</w:body></w:document>
`))

// docxParts are the fixed package parts; word/document.xml is rendered from docxTmpl.
var docxParts = map[string]string{
	"[Content_Types].xml": `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">
<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>
<Default Extension="xml" ContentType="application/xml"/>
<Override PartName="/word/document.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"/>
<Override PartName="/word/styles.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.styles+xml"/>
</Types>`,
	"_rels/.rels": `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="word/document.xml"/>
</Relationships>`,
	"word/_rels/document.xml.rels": `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/styles" Target="styles.xml"/>
</Relationships>`,
	"word/styles.xml": `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<w:styles xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main">
<w:docDefaults><w:rPrDefault><w:rPr><w:rFonts w:ascii="Arial" w:hAnsi="Arial" w:cs="Arial"/><w:sz w:val="21"/></w:rPr></w:rPrDefault>
<w:pPrDefault><w:pPr><w:spacing w:after="60"/></w:pPr></w:pPrDefault></w:docDefaults>
<w:style w:type="paragraph" w:default="1" w:styleId="Normal"><w:name w:val="Normal"/></w:style>
<w:style w:type="paragraph" w:styleId="Title"><w:name w:val="Title"/><w:basedOn w:val="Normal"/><w:next w:val="Normal"/><w:rPr><w:b/><w:sz w:val="36"/></w:rPr></w:style>
<w:style w:type="paragraph" w:styleId="Heading1"><w:name w:val="heading 1"/><w:basedOn w:val="Normal"/><w:next w:val="Normal"/><w:pPr><w:keepNext/><w:spacing w:before="240" w:after="60"/><w:outlineLvl w:val="0"/></w:pPr><w:rPr><w:b/><w:sz w:val="26"/></w:rPr></w:style>
</w:styles>`,
}

// DOCX renders d as a minimal WordprocessingML package (A4, 2 cm margins, Arial, no tables or text boxes).
func (d Doc) DOCX() ([]byte, error) {
	var doc bytes.Buffer
	err := docxTmpl.Execute(&doc, struct {
		Name, Contact string
		Sections      []section
	}{d.Name, d.Contact, d.sections()})
	if err != nil {
		return nil, fmt.Errorf("render docx: %w", err)
	}
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	// [Content_Types].xml goes first, as Office expects.
	for _, name := range []string{"[Content_Types].xml", "_rels/.rels", "word/_rels/document.xml.rels", "word/styles.xml", "word/document.xml"} {
		w, err := zw.Create(name)
		if err != nil {
			return nil, fmt.Errorf("render docx: %w", err)
		}
		body := docxParts[name]
		if name == "word/document.xml" {
			body = doc.String()
		}
		if _, err := w.Write([]byte(body)); err != nil {
			return nil, fmt.Errorf("render docx: %w", err)
		}
	}
	if err := zw.Close(); err != nil {
		return nil, fmt.Errorf("render docx: %w", err)
	}
	return buf.Bytes(), nil
}
