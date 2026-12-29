package jobimport

import (
	"bytes"
	"encoding/json"
	"html"
	"math"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/offerbase/offerbase/internal/jobs"
	nethtml "golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// ---- ATS public JSON APIs ----

type greenhouseJob struct {
	Title               string `json:"title"`
	CompanyName         string `json:"company_name"`
	Content             string `json:"content"` // HTML, entity-escaped once more
	ApplicationDeadline string `json:"application_deadline"`
	Location            struct {
		Name string `json:"name"`
	} `json:"location"`
	PayInputRanges []struct {
		MinCents     *float64 `json:"min_cents"`
		MaxCents     *float64 `json:"max_cents"`
		CurrencyType string   `json:"currency_type"`
		Title        string   `json:"title"`
		Blurb        string   `json:"blurb"`
	} `json:"pay_input_ranges"`
}

func fromGreenhouse(body []byte) (jobs.Job, bool) {
	var g greenhouseJob
	if json.Unmarshal(body, &g) != nil {
		return jobs.Job{}, false
	}
	j := jobs.Job{Title: g.Title, Company: g.CompanyName, Location: g.Location.Name,
		Description: htmlToText(html.UnescapeString(g.Content)), Deadline: date(g.ApplicationDeadline)}
	for _, p := range g.PayInputRanges {
		// Greenhouse doesn't state the interval; hourly ranges say so in their title or blurb.
		if strings.Contains(strings.ToLower(p.Title+p.Blurb), "hour") || p.MinCents == nil {
			continue
		}
		j.SalaryMin, j.SalaryMax, j.SalaryCurrency = cents(p.MinCents), cents(p.MaxCents), p.CurrencyType
		break
	}
	return j, true
}

func cents(c *float64) *int {
	if c == nil {
		return nil
	}
	return num(*c / 100)
}

type leverPosting struct {
	Text        string `json:"text"`
	Description string `json:"description"`
	Additional  string `json:"additional"`
	Categories  struct {
		Location string `json:"location"`
	} `json:"categories"`
	Lists []struct {
		Text    string `json:"text"`
		Content string `json:"content"` // <li> items
	} `json:"lists"`
	SalaryRange *struct {
		Min      *float64 `json:"min"`
		Max      *float64 `json:"max"`
		Currency string   `json:"currency"`
		Interval string   `json:"interval"`
	} `json:"salaryRange"`
}

func fromLever(body []byte, company string) (jobs.Job, bool) {
	var l leverPosting
	if json.Unmarshal(body, &l) != nil {
		return jobs.Job{}, false
	}
	h := l.Description
	for _, list := range l.Lists {
		h += "<h3>" + list.Text + "</h3><ul>" + list.Content + "</ul>"
	}
	j := jobs.Job{Title: l.Text, Company: company, Location: l.Categories.Location,
		Description: htmlToText(h + l.Additional)}
	if s := l.SalaryRange; s != nil && s.Interval == "per-year-salary" {
		j.SalaryMin, j.SalaryMax, j.SalaryCurrency = fnum(s.Min), fnum(s.Max), s.Currency
	}
	return j, true
}

type ashbyBoard struct {
	Jobs []struct {
		ID              string `json:"id"`
		Title           string `json:"title"`
		Location        string `json:"location"`
		DescriptionHTML string `json:"descriptionHtml"`
		Compensation    *struct {
			SummaryComponents []struct {
				CompensationType string   `json:"compensationType"`
				Interval         string   `json:"interval"`
				CurrencyCode     string   `json:"currencyCode"`
				MinValue         *float64 `json:"minValue"`
				MaxValue         *float64 `json:"maxValue"`
			} `json:"summaryComponents"`
		} `json:"compensation"`
	} `json:"jobs"`
}

func fromAshby(body []byte, company, id string) (jobs.Job, bool) {
	var b ashbyBoard
	if json.Unmarshal(body, &b) != nil {
		return jobs.Job{}, false
	}
	for _, a := range b.Jobs {
		if !strings.EqualFold(a.ID, id) {
			continue
		}
		j := jobs.Job{Title: a.Title, Company: company, Location: a.Location, Description: htmlToText(a.DescriptionHTML)}
		if a.Compensation != nil {
			for _, c := range a.Compensation.SummaryComponents {
				if c.CompensationType == "Salary" && c.Interval == "1 YEAR" {
					j.SalaryMin, j.SalaryMax, j.SalaryCurrency = fnum(c.MinValue), fnum(c.MaxValue), c.CurrencyCode
					break
				}
			}
		}
		return j, true
	}
	return jobs.Job{}, false
}

// ---- HTML pages: schema.org JobPosting JSON-LD, then readable-text fallback ----

// postingSigns are phrases a single job ad uses. A page needs two of them, so a home page, a list of jobs or an
// unrelated page isn't saved as a job.
var postingSigns = []string{"responsibilities", "qualifications", "requirements", "about the role", "about the job",
	"job description", "the role", "you will", "you'll", "you’ll", "who you are", "what you bring", "years of experience",
	"we are looking for", "we're looking for", "we’re looking for", "equal opportunity", "full-time", "apply now", "apply for this job"}

// resultList matches the heading of a job search page, whose snippets otherwise read like one ad.
var resultList = regexp.MustCompile(`jobs? search results|\d (jobs|roles|positions|openings) (matched|found)`)

func readsLikePosting(text string, u *url.URL) bool {
	if strings.Trim(u.Path, "/") == "" && u.RawQuery == "" {
		return false
	}
	text = strings.ToLower(text)
	if resultList.MatchString(text) {
		return false
	}
	n := 0
	for _, s := range postingSigns {
		if strings.Contains(text, s) {
			n++
		}
	}
	return n >= 2
}

// slugName turns an ATS board slug into a company name: "acme-labs" is "Acme Labs".
func slugName(slug string) string {
	words := strings.FieldsFunc(slug, func(r rune) bool { return r == '-' || r == '_' })
	for i, w := range words {
		words[i] = strings.ToUpper(w[:1]) + w[1:]
	}
	return strings.Join(words, " ")
}

// fromHTML reports false when the page is not one job posting.
func fromHTML(body []byte, u *url.URL) (jobs.Job, bool) {
	doc, err := nethtml.Parse(bytes.NewReader(body))
	if err != nil {
		return jobs.Job{}, false
	}
	var j jobs.Job
	var title, main, article, bodyEl *nethtml.Node
	var ld map[string]any
	var walk func(*nethtml.Node)
	walk = func(n *nethtml.Node) {
		if n.Type == nethtml.ElementNode {
			switch n.DataAtom {
			case atom.Title:
				if title == nil {
					title = n
				}
			case atom.Main:
				if main == nil {
					main = n
				}
			case atom.Article:
				if article == nil {
					article = n
				}
			case atom.Body:
				bodyEl = n
			case atom.Meta:
				switch attr(n, "property") {
				case "og:title":
					j.Title = attr(n, "content")
				case "og:site_name":
					j.Company = attr(n, "content")
				}
			case atom.Script:
				if ld == nil && strings.Contains(attr(n, "type"), "ld+json") && n.FirstChild != nil {
					var v any
					if json.Unmarshal([]byte(n.FirstChild.Data), &v) == nil {
						ld = findPosting(v)
					}
				}
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)

	if j.Title == "" && title != nil {
		j.Title = strings.Join(strings.Fields(textOf(title)), " ")
	}
	if j.Company == "" {
		j.Company = strings.TrimPrefix(u.Hostname(), "www.")
	}
	for _, n := range []*nethtml.Node{main, article, bodyEl} {
		if n != nil {
			j.Description = clip(tidy(textOf(n)), 20000)
			break
		}
	}
	if ld != nil {
		fromJSONLD(ld, &j)
	}
	return j, ld != nil || readsLikePosting(j.Description, u)
}

// findPosting returns the first JobPosting object in a JSON-LD value (plain, array or @graph).
func findPosting(v any) map[string]any {
	switch x := v.(type) {
	case []any:
		for _, e := range x {
			if p := findPosting(e); p != nil {
				return p
			}
		}
	case map[string]any:
		if isType(x["@type"], "JobPosting") {
			return x
		}
		if g, ok := x["@graph"]; ok {
			return findPosting(g)
		}
	}
	return nil
}

func isType(v any, t string) bool {
	switch x := v.(type) {
	case string:
		return x == t
	case []any:
		for _, e := range x {
			if e == t {
				return true
			}
		}
	}
	return false
}

// fromJSONLD overwrites j's fields with the ones the JobPosting has.
func fromJSONLD(p map[string]any, j *jobs.Job) {
	set := func(dst *string, s string) {
		if s != "" {
			*dst = s
		}
	}
	set(&j.Title, str(p["title"]))
	set(&j.Description, htmlToText(str(p["description"])))
	set(&j.Company, str(p["hiringOrganization"]))
	loc := location(p["jobLocation"])
	if loc == "" && str(p["jobLocationType"]) == "TELECOMMUTE" {
		loc = "Remote"
	}
	set(&j.Location, loc)
	j.Deadline = date(str(p["validThrough"]))
	if s, ok := p["baseSalary"].(map[string]any); ok {
		j.SalaryCurrency = str(s["currency"])
		unit := str(s["unitText"])
		var lo, hi *int
		switch v := s["value"].(type) {
		case map[string]any:
			if unit == "" {
				unit = str(v["unitText"])
			}
			if lo, hi = num(v["minValue"]), num(v["maxValue"]); lo == nil && hi == nil {
				lo = num(v["value"])
				hi = lo
			}
		default:
			lo = num(v)
			hi = lo
		}
		// Annual only. With no unit, take values that can only be annual.
		if strings.EqualFold(unit, "YEAR") || (unit == "" && lo != nil && *lo >= 1000) {
			j.SalaryMin, j.SalaryMax = lo, hi
		} else {
			j.SalaryCurrency = ""
		}
	}
}

// str reads a JSON-LD text value: a string, or an object's "name".
func str(v any) string {
	switch x := v.(type) {
	case string:
		return strings.TrimSpace(html.UnescapeString(x))
	case map[string]any:
		return str(x["name"])
	}
	return ""
}

func location(v any) string {
	switch x := v.(type) {
	case string:
		return strings.TrimSpace(x)
	case []any:
		var parts []string
		for _, e := range x {
			if s := location(e); s != "" && !containsStr(parts, s) {
				parts = append(parts, s)
			}
		}
		return strings.Join(parts, "; ")
	case map[string]any:
		a, ok := x["address"].(map[string]any)
		if !ok {
			if s := location(x["address"]); s != "" {
				return s
			}
			return str(x["name"])
		}
		var parts []string
		for _, k := range []string{"addressLocality", "addressRegion", "addressCountry"} {
			if s := str(a[k]); s != "" && !containsStr(parts, s) {
				parts = append(parts, s)
			}
		}
		return strings.Join(parts, ", ")
	}
	return ""
}

func containsStr(list []string, s string) bool {
	for _, e := range list {
		if e == s {
			return true
		}
	}
	return false
}

// num reads a JSON number or numeric string as a whole, non-negative int32-range amount.
func num(v any) *int {
	var f float64
	switch x := v.(type) {
	case float64:
		f = x
	case string:
		var err error
		if f, err = strconv.ParseFloat(strings.ReplaceAll(strings.TrimSpace(x), ",", ""), 64); err != nil {
			return nil
		}
	default:
		return nil
	}
	if f < 0 || f > math.MaxInt32 || math.IsNaN(f) {
		return nil
	}
	n := int(math.Round(f))
	return &n
}

func fnum(f *float64) *int {
	if f == nil {
		return nil
	}
	return num(*f)
}

// date returns the YYYY-MM-DD prefix of a date or date-time, or nil.
func date(s string) *string {
	if len(s) < 10 {
		return nil
	}
	if d, err := time.Parse(time.DateOnly, s[:10]); err != nil || d.Year() < 1 {
		return nil
	}
	d := s[:10]
	return &d
}

func attr(n *nethtml.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return strings.TrimSpace(a.Val)
		}
	}
	return ""
}

// ---- HTML → plain text ----

var skipped = map[atom.Atom]bool{atom.Script: true, atom.Style: true, atom.Nav: true, atom.Footer: true,
	atom.Header: true, atom.Aside: true, atom.Noscript: true, atom.Template: true, atom.Svg: true,
	atom.Iframe: true, atom.Head: true, atom.Form: true, atom.Button: true}

var blocks = map[atom.Atom]bool{atom.P: true, atom.Div: true, atom.Section: true, atom.Article: true,
	atom.Main: true, atom.H1: true, atom.H2: true, atom.H3: true, atom.H4: true, atom.H5: true, atom.H6: true,
	atom.Ul: true, atom.Ol: true, atom.Table: true, atom.Tr: true, atom.Blockquote: true, atom.Pre: true,
	atom.Dl: true, atom.Dt: true, atom.Dd: true, atom.Hr: true}

// htmlToText converts an HTML (or plain text) description into text with paragraph breaks and "• " bullets.
func htmlToText(s string) string {
	if !strings.Contains(s, "<") {
		return tidy(html.UnescapeString(s))
	}
	doc, err := nethtml.Parse(strings.NewReader(s))
	if err != nil {
		return ""
	}
	return tidy(textOf(doc))
}

// textOf renders n's visible text with "\n" for line breaks, "\n\n" around blocks and "\n• " before list items.
func textOf(n *nethtml.Node) string {
	var b strings.Builder
	var walk func(*nethtml.Node)
	walk = func(n *nethtml.Node) {
		if n.Type == nethtml.TextNode {
			f := strings.Join(strings.Fields(n.Data), " ")
			r, _ := utf8.DecodeRuneInString(n.Data)
			l, _ := utf8.DecodeLastRuneInString(n.Data)
			if unicode.IsSpace(r) {
				b.WriteByte(' ')
			}
			b.WriteString(f)
			if f != "" && unicode.IsSpace(l) {
				b.WriteByte(' ')
			}
			return
		}
		el := n.Type == nethtml.ElementNode
		if el && skipped[n.DataAtom] {
			return
		}
		switch {
		case el && n.DataAtom == atom.Br:
			b.WriteString("\n")
		case el && n.DataAtom == atom.Li:
			b.WriteString("\n• ")
		case el && blocks[n.DataAtom]:
			b.WriteString("\n\n")
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
		if el && blocks[n.DataAtom] {
			b.WriteString("\n\n")
		}
	}
	walk(n)
	return b.String()
}

// tidy trims lines, collapses blank runs to one blank line and joins a lone bullet with the text after it.
func tidy(s string) string {
	var out []string
	blank, bullet := false, false
	for _, line := range strings.Split(s, "\n") {
		line = strings.Join(strings.Fields(line), " ")
		switch {
		case line == "•":
			bullet, blank = true, false
			continue
		case line == "":
			blank = !bullet && len(out) > 0
			continue
		}
		if bullet && !strings.HasPrefix(line, "• ") {
			line = "• " + line
		}
		if blank {
			out = append(out, "")
		}
		out = append(out, line)
		blank, bullet = false, false
	}
	return strings.Join(out, "\n")
}

// clip cuts s to at most n bytes on a rune boundary (jobs limits are in bytes).
func clip(s string, n int) string {
	if len(s) <= n {
		return s
	}
	for n > 0 && !utf8.RuneStart(s[n]) {
		n--
	}
	return strings.TrimSpace(s[:n])
}
