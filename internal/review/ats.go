package review

import (
	"fmt"
	"math"
	"regexp"
	"sort"
	"strings"
	"unicode"
)

// Check weights. They sum to 100, so the score is the sum of points.
const (
	ptsKeywords = 45 // the posting's skill terms found in the resume
	ptsSections = 15 // experience, education and skills headings (5 each)
	ptsContact  = 10 // email (5) and a phone number or profile link (5)
	ptsDates    = 10 // at least two readable date ranges (one range = half)
	ptsLength   = 10 // 350–1100 words, linear falloff outside
	ptsBullets  = 10 // share of experience lines opening with an action verb and holding a number

	maxKeywords             = 25 // only the posting's most frequent terms count
	minWords, maxWords      = 350, 1100
	keywordPass, bulletPass = 0.7, 0.5
)

type ATSCheck struct {
	ID        string  `json:"id"`
	Label     string  `json:"label"`
	Passed    bool    `json:"passed"`
	Points    float64 `json:"points"`
	MaxPoints float64 `json:"max_points"`
	Detail    string  `json:"detail"`
	Fix       string  `json:"fix"` // empty when passed
}

type Keywords struct {
	Matched []string `json:"matched"`
	Missing []string `json:"missing"`
}

type ATS struct {
	Score    int        `json:"score"`
	Checks   []ATSCheck `json:"checks"`
	Keywords Keywords   `json:"keywords"`
}

// Score runs the deterministic ATS checks of resume against a job posting. No AI is involved.
func Score(resume, jobTitle, jobDescription string) ATS {
	kw, kwCheck := keywordCheck(resume, jobTitle+"\n"+jobDescription)
	sections := sectionsOf(resume)
	out := ATS{Keywords: kw, Checks: []ATSCheck{kwCheck, sectionCheck(sections), contactCheck(resume),
		dateCheck(resume), lengthCheck(resume), bulletCheck(resume, sections)}}
	sum := 0.0
	for _, c := range out.Checks {
		sum += c.Points
	}
	out.Score = int(math.Round(sum))
	return out
}

func round1(f float64) float64 { return math.Round(f*10) / 10 }

func check(id, label string, maxPts, share float64, pass bool, detail, fix string) ATSCheck {
	c := ATSCheck{ID: id, Label: label, Passed: pass, Points: round1(maxPts * min(max0(share), 1)), MaxPoints: maxPts, Detail: detail}
	if !pass {
		c.Fix = fix
	}
	return c
}

func max0(f float64) float64 { return math.Max(f, 0) }

// capitalOnly terms are also everyday English words; a lone token counts only when it is capitalized
// ("Go", "React"), never as "go above and beyond" or "react quickly". Aliases such as "golang" always count.
var capitalOnly = map[string]bool{"go": true, "react": true, "swift": true, "rust": true, "spark": true,
	"excel": true, "unity": true, "dart": true, "helm": true, "flask": true, "jest": true}

type token struct{ orig, low string }

// tokenize splits text into words, keeping vocabulary spellings with punctuation whole ("c++", ".net",
// "ci/cd", "front-end") and splitting other words on "/" and "-" ("Go/Python" → "Go", "Python").
func tokenize(text string) []token {
	var out []token
	add := func(s string) {
		if s != "" {
			out = append(out, token{s, strings.ToLower(s)})
		}
	}
	for _, f := range strings.FieldsFunc(text, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r) && !strings.ContainsRune("+#./-&", r)
	}) {
		f = strings.TrimRight(f, ".-/&")
		if vocabWords[strings.ToLower(f)] {
			add(f)
			continue
		}
		for _, p := range strings.FieldsFunc(f, func(r rune) bool { return r == '/' || r == '-' }) {
			add(strings.Trim(p, ".&"))
		}
	}
	return out
}

// terms counts the vocabulary terms in text by canonical name, longest phrase first, alias-normalized.
func terms(text string) map[string]int {
	toks := tokenize(text)
	found := map[string]int{}
	for i := 0; i < len(toks); {
		n := min(maxPhraseWords, len(toks)-i)
		for ; n > 0; n-- {
			parts := make([]string, n)
			for k := range n {
				parts[k] = toks[i+k].low
			}
			key := strings.Join(parts, " ")
			canon, ok := vocab[key]
			if ok && n == 1 && capitalOnly[key] && !unicode.IsUpper([]rune(toks[i].orig)[0]) {
				ok = false
			}
			if ok {
				found[canon]++
				break
			}
		}
		i += max(n, 1)
	}
	return found
}

func keywordCheck(resume, posting string) (Keywords, ATSCheck) {
	want := terms(posting)
	list := make([]string, 0, len(want))
	for t := range want {
		list = append(list, t)
	}
	sort.Slice(list, func(a, b int) bool {
		if want[list[a]] != want[list[b]] {
			return want[list[a]] > want[list[b]]
		}
		return list[a] < list[b]
	})
	list = list[:min(len(list), maxKeywords)]
	have := terms(resume)
	kw := Keywords{Matched: []string{}, Missing: []string{}}
	for _, t := range list {
		if have[t] > 0 {
			kw.Matched = append(kw.Matched, t)
		} else {
			kw.Missing = append(kw.Missing, t)
		}
	}
	const id, label = "keywords", "Keywords from the job posting"
	if len(list) == 0 {
		return kw, check(id, label, ptsKeywords, 1, true, "We found no skill terms in this posting to compare.", "")
	}
	share := float64(len(kw.Matched)) / float64(len(list))
	missing := kw.Missing[:min(len(kw.Missing), 8)]
	return kw, check(id, label, ptsKeywords, share, share >= keywordPass,
		fmt.Sprintf("Your resume mentions %d of the posting's %d key terms.", len(kw.Matched), len(list)),
		"Where it is true for you, use the posting's wording for: "+strings.Join(missing, ", ")+
			". Don't add skills you don't have.")
}

// sectionNames maps heading spellings (lowercase, without a trailing colon) to a section.
var sectionNames = map[string]string{}

func init() {
	for sec, names := range map[string]string{
		"experience": "experience|work experience|professional experience|employment|employment history|work history|career history|relevant experience|career|professional background",
		"education":  "education|academic background|education and training|qualifications|academic qualifications|education & training",
		"skills":     "skills|technical skills|core skills|key skills|skills & tools|skills and tools|core competencies|competencies|technologies|tech stack|top skills|tools",
		"other":      "summary|profile|professional summary|about|about me|objective|projects|personal projects|certifications|certificates|awards|honors|publications|volunteering|volunteer experience|languages|interests|contact|references|achievements|leadership",
	} {
		for _, n := range strings.Split(names, "|") {
			sectionNames[n] = sec
		}
	}
}

// heading returns the section a line opens ("experience", "education", "skills", "other") or "".
// "Skills: Go, SQL" opens the skills section inline.
func heading(line string) string {
	l := strings.ToLower(strings.TrimSpace(line))
	if s := sectionNames[strings.TrimSpace(strings.TrimSuffix(l, ":"))]; s != "" {
		return s
	}
	if before, _, ok := strings.Cut(l, ":"); ok {
		return sectionNames[strings.TrimSpace(before)]
	}
	return ""
}

// sectionsOf returns the lines under each section heading (headings themselves excluded).
func sectionsOf(resume string) map[string][]string {
	out := map[string][]string{}
	cur := ""
	for _, l := range strings.Split(resume, "\n") {
		if h := heading(l); h != "" {
			cur = h
			if _, ok := out[h]; !ok {
				out[h] = []string{} // present even if empty
			}
			continue
		}
		if cur != "" && strings.TrimSpace(l) != "" {
			out[cur] = append(out[cur], l)
		}
	}
	return out
}

func sectionCheck(sections map[string][]string) ATSCheck {
	var missing []string
	for _, s := range []string{"experience", "education", "skills"} {
		if _, ok := sections[s]; !ok {
			missing = append(missing, strings.ToUpper(s[:1])+s[1:])
		}
	}
	found := 3 - len(missing)
	return check("sections", "Standard section headings", ptsSections, float64(found)/3, found == 3,
		fmt.Sprintf("Found %d of 3 standard headings (Experience, Education, Skills).", found),
		"Add a clear heading on its own line for: "+strings.Join(missing, ", ")+".")
}

var (
	emailRe = regexp.MustCompile(`(?i)[a-z0-9._%+-]+@[a-z0-9.-]+\.[a-z]{2,}`)
	phoneRe = regexp.MustCompile(`\+?\(?\d[\d\s().-]{7,}\d`)
	linkRe  = regexp.MustCompile(`(?i)(linkedin\.com/|github\.com/|gitlab\.com/|behance\.net/|dribbble\.com/|https?://\S+|www\.\S+)`)
)

func hasPhone(text string) bool {
	for _, m := range phoneRe.FindAllString(dateRangeRe.ReplaceAllString(text, " "), -1) { // "2019 - 2023" is not a phone
		if d := strings.Count(strings.Map(func(r rune) rune {
			if unicode.IsDigit(r) {
				return 'd'
			}
			return -1
		}, m), "d"); d >= 9 && d <= 15 {
			return true
		}
	}
	return false
}

func contactCheck(resume string) ATSCheck {
	email, reach := emailRe.MatchString(resume), hasPhone(resume) || linkRe.MatchString(resume)
	var fixes []string
	if !email {
		fixes = append(fixes, "Add your email address near the top.")
	}
	if !reach {
		fixes = append(fixes, "Add a phone number or a LinkedIn, GitHub or portfolio link.")
	}
	got := 0.0
	if email {
		got += 0.5
	}
	if reach {
		got += 0.5
	}
	return check("contact", "Contact details", ptsContact, got, email && reach,
		fmt.Sprintf("Email: %s. Phone or link: %s.", yesNo(email), yesNo(reach)), strings.Join(fixes, " "))
}

func yesNo(b bool) string {
	if b {
		return "found"
	}
	return "not found"
}

const (
	month = `(?:jan|feb|mar|apr|may|jun|jul|aug|sep|sept|oct|nov|dec)[a-z]*\.?`
	year  = `(?:19|20)\d{2}`
	date  = `(?:` + month + `\s+` + year + `|\d{1,2}/` + year + `|` + year + `)`
)

// dateRangeRe matches "2021 – 2024", "Jan 2021 - Present", "03/2020–05/2022" and similar.
var dateRangeRe = regexp.MustCompile(`(?i)\b` + date + `\s*(?:-|–|—|to)\s*(?:` + date + `|present|current|now|today)\b`)

func dateCheck(resume string) ATSCheck {
	n := len(dateRangeRe.FindAllString(resume, -1))
	return check("dates", "Readable dates", ptsDates, float64(n)/2, n >= 2,
		fmt.Sprintf("Found %d date range(s) in a format ATS software reads.", n),
		`Give each role a date range like "Jan 2021 – Present", "2019 – 2023" or "03/2020 – 05/2022".`)
}

// lengthShare is 1 for 350–1100 words, rising linearly from 0 below and falling to 0 at twice the maximum.
func lengthShare(words int) float64 {
	switch {
	case words < minWords:
		return float64(words) / minWords
	case words > maxWords:
		return float64(2*maxWords-words) / maxWords
	}
	return 1
}

func lengthCheck(resume string) ATSCheck {
	n := len(strings.Fields(resume))
	fix := fmt.Sprintf("Cut it toward %d words: drop older or less relevant detail.", maxWords)
	if n < minWords {
		fix = fmt.Sprintf("Expand it toward %d words with more detail about your real work and results.", minWords)
	}
	return check("length", "Length", ptsLength, lengthShare(n), n >= minWords && n <= maxWords,
		fmt.Sprintf("%d words (aim for %d–%d).", n, minWords, maxWords), fix)
}

// bulletLines are the experience lines that describe work: at least 4 words, not a role/date line.
// Without an Experience heading, every line counts.
func bulletLines(resume string, sections map[string][]string) []string {
	lines, ok := sections["experience"]
	if !ok {
		lines = strings.Split(resume, "\n")
	}
	var out []string
	for _, l := range lines {
		l = strings.TrimLeft(strings.TrimSpace(l), "•-*·▪–—◦‣> ")
		if len(strings.Fields(l)) >= 4 && !dateRangeRe.MatchString(l) && heading(l) == "" {
			out = append(out, l)
		}
	}
	return out
}

func strongBullet(l string) bool {
	first := strings.ToLower(strings.TrimFunc(strings.Fields(l)[0], func(r rune) bool { return !unicode.IsLetter(r) }))
	return actionVerbs[first] && strings.ContainsFunc(l, unicode.IsDigit)
}

func bulletCheck(resume string, sections map[string][]string) ATSCheck {
	lines := bulletLines(resume, sections)
	strong := 0
	for _, l := range lines {
		if strongBullet(l) {
			strong++
		}
	}
	share := 0.0
	if len(lines) > 0 {
		share = float64(strong) / float64(len(lines))
	}
	return check("bullets", "Action verbs and numbers", ptsBullets, share, share >= bulletPass,
		fmt.Sprintf("%d of %d experience lines start with an action verb and include a number.", strong, len(lines)),
		`Start experience lines with an action verb ("Built", "Led", "Reduced") and add a real number where you have one (users, team size, time or money saved).`)
}
