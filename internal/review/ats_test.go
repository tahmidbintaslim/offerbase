package review

import (
	"os"
	"reflect"
	"slices"
	"sort"
	"testing"
)

func keys(m map[string]int) []string {
	out := []string{}
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func TestTerms(t *testing.T) {
	for _, tc := range []struct {
		name, text string
		want       []string
	}{
		{"aliases", "postgres, k8s and JS", []string{"javascript", "kubernetes", "postgresql"}},
		{"alias equals canonical", "PostgreSQL on Kubernetes", []string{"kubernetes", "postgresql"}},
		{"phrases beat words", "machine learning and distributed systems", []string{"distributed systems", "machine learning"}},
		{"punctuated terms", "C++, C#, .NET, Node.js, CI/CD.", []string{".net", "c#", "c++", "ci/cd", "node.js"}},
		{"slash and hyphen split", "Go/Python, front-end and cross-functional", []string{"cross-functional collaboration", "frontend", "go", "python"}},
		{"word boundary", "google golfing javascripting", []string{}},
		{"go capitalized", "We use Go daily", []string{"go"}},
		{"golang alias", "golang services", []string{"go"}},
		{"go lowercase is a verb", "go above and beyond, react quickly", []string{}},
		{"React capitalized", "React and Rust", []string{"react", "rust"}},
		{"case-insensitive", "AWS aws Aws", []string{"aws"}},
	} {
		if got := keys(terms(tc.text)); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s: got %v want %v", tc.name, got, tc.want)
		}
	}
	if n := terms("Postgres and PostgreSQL and psql")["postgresql"]; n != 3 {
		t.Errorf("alias counts: %d", n)
	}
}

func TestHeadings(t *testing.T) {
	for line, want := range map[string]string{
		"Experience": "experience", "WORK HISTORY": "experience", "Professional Experience:": "experience",
		"Education": "education", "Academic Background": "education",
		"Skills": "skills", "Technical Skills": "skills", "Skills: Go, SQL": "skills", "Core Competencies": "skills",
		"Projects": "other", "Led the experience team": "", "I have skills": "", "": "",
	} {
		if got := heading(line); got != want {
			t.Errorf("%q: got %q want %q", line, got, want)
		}
	}
}

func TestDateRanges(t *testing.T) {
	for text, want := range map[string]int{
		"2021 – 2024": 1, "Jan 2021 - Present": 1, "03/2020–05/2022": 1, "September 2019 to current": 1,
		"Mar. 2018 — Dec. 2019": 1, "2015-2017 and 2017 - now": 2, "In 2021 we shipped": 0, "1-2 years": 0,
		"Call 2021 1234": 0,
	} {
		if got := len(dateRangeRe.FindAllString(text, -1)); got != want {
			t.Errorf("%q: got %d want %d", text, got, want)
		}
	}
}

func TestLengthShare(t *testing.T) {
	for words, want := range map[int]float64{0: 0, 175: 0.5, 350: 1, 800: 1, 1100: 1, 1650: 0.5, 2200: 0, 3000: -0.7272727272727273} {
		if got := lengthShare(words); got != want {
			t.Errorf("%d words: got %v want %v", words, got, want)
		}
	}
	if c := lengthCheck("too short"); c.Points > 0.1 || c.Passed || c.Fix == "" {
		t.Errorf("short: %+v", c)
	}
}

func TestContact(t *testing.T) {
	for text, want := range map[string]float64{
		"ada@example.com\n+44 20 7946 0958": 10, "ada@example.com github.com/ada": 10, "ada@example.com": 5,
		"(555) 123-4567 x": 5, "2019 - 2023 2020": 0, "nothing here": 0,
	} {
		if got := contactCheck(text).Points; got != want {
			t.Errorf("%q: got %v want %v", text, got, want)
		}
	}
}

func fixture(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile("testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestScoreStrongVsWeak(t *testing.T) {
	posting := fixture(t, "posting.txt")
	strong := Score(fixture(t, "strong.txt"), "Senior Backend Engineer (Go)", posting)
	weak := Score(fixture(t, "weak.txt"), "Senior Backend Engineer (Go)", posting)
	t.Logf("strong: %+v", strong)
	t.Logf("weak: %+v", weak)
	if strong.Score < 85 || weak.Score > 30 {
		t.Fatalf("strong %d, weak %d", strong.Score, weak.Score)
	}
	total := 0.0
	for _, c := range strong.Checks {
		total += c.MaxPoints
		if !c.Passed {
			t.Errorf("strong resume failed %s: %s", c.ID, c.Detail)
		}
	}
	if total != 100 {
		t.Errorf("weights sum to %v", total)
	}
	for _, c := range weak.Checks {
		if !c.Passed && c.Fix == "" {
			t.Errorf("failed check %s has no fix", c.ID)
		}
	}
	if !slices.Contains(strong.Keywords.Matched, "go") || !slices.Contains(strong.Keywords.Matched, "postgresql") {
		t.Errorf("strong keywords: %+v", strong.Keywords)
	}
	if !slices.Contains(weak.Keywords.Missing, "kubernetes") || !slices.Contains(weak.Keywords.Matched, "python") {
		t.Errorf("weak keywords: %+v", weak.Keywords)
	}
}
