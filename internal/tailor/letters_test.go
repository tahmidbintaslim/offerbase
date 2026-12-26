package tailor_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/offerbase/offerbase/internal/apitest"
	"github.com/offerbase/offerbase/internal/tailor"
)

func TestCoverLetterGrounds(t *testing.T) {
	p := &provider{}
	e := setup(t, p, 5)
	f := seed(t, e)
	p.answer = `{"paragraphs":[
		{"text":"I'd like to join Globex as a Senior Go Engineer.","evidence_ids":[]},
		{"text":"At Acme I built payment APIs in Go serving 2 million users.","evidence_ids":["` + f.role + `"]},
		{"text":"I also cut p99 latency by 40% by rewriting the Postgres query layer.","evidence_ids":["` + strings.ToUpper(f.ach) + `"]},
		{"text":"I grew revenue 300% as CTO.","evidence_ids":["` + f.foreign + `"]},
		{"text":"I led 12 engineers at Stripe.","evidence_ids":["` + f.role + `"]},
		{"text":"In 2019 I founded a startup.","evidence_ids":[]},
		{"text":"   ","evidence_ids":[]},
		{"text":"Thank you for reading.","evidence_ids":[]}]}`
	w := apitest.Do(t, e.H, "POST", "/api/jobs/"+f.job+"/cover-letter", nil, e.CookA)
	var l tailor.Letter
	json.Unmarshal(w.Body.Bytes(), &l)
	if w.Code != 200 || len(l.Paragraphs) != 4 || l.Dropped != 4 {
		t.Fatalf("letter: %d %s", w.Code, w.Body)
	}
	if l.Paragraphs[2].EvidenceIDs[0] != f.ach || len(l.Paragraphs[0].EvidenceIDs) != 0 {
		t.Errorf("evidence ids: %+v", l.Paragraphs)
	}
	for _, para := range l.Paragraphs {
		if strings.Contains(para.Text, "Stripe") || strings.Contains(para.Text, "300%") || strings.Contains(para.Text, "2019") {
			t.Errorf("ungrounded paragraph kept: %q", para.Text)
		}
	}
	if w := apitest.Do(t, e.H, "POST", "/api/jobs/"+f.job+"/cover-letter", nil, e.CookB); w.Code != 404 {
		t.Fatalf("other owner: %d", w.Code)
	}
}

func TestInterviewPrep(t *testing.T) {
	p := &provider{}
	e := setup(t, p, 5)
	f := seed(t, e)
	p.answer = `{"questions":[
		{"question":"Tell us about a time you improved performance.","why":"The role owns latency.","evidence_ids":["` + f.ach + `","` + f.unverified + `"]},
		{"question":"How would you design a payments API?","why":"Core of the job.","evidence_ids":["` + f.role + `","` + f.foreign + `"]},
		{"question":"Have you run Kubernetes in production?","why":"They run it.","evidence_ids":[]},
		{"question":"","why":"empty","evidence_ids":[]}]}`
	w := apitest.Do(t, e.H, "POST", "/api/jobs/"+f.job+"/interview-prep", nil, e.CookA)
	var pr tailor.Prep
	json.Unmarshal(w.Body.Bytes(), &pr)
	if w.Code != 200 || len(pr.Questions) != 3 {
		t.Fatalf("prep: %d %s", w.Code, w.Body)
	}
	if strings.Join(pr.Questions[0].EvidenceIDs, ",") != f.ach || strings.Join(pr.Questions[1].EvidenceIDs, ",") != f.role || len(pr.Questions[2].EvidenceIDs) != 0 {
		t.Errorf("only the owner's verified stories may be suggested: %+v", pr.Questions)
	}
	// Daily cap of 5 counts prep calls too: 4 more succeed, the 6th is refused.
	for range 4 {
		apitest.Do(t, e.H, "POST", "/api/jobs/"+f.job+"/interview-prep", nil, e.CookA)
	}
	if w := apitest.Do(t, e.H, "POST", "/api/jobs/"+f.job+"/interview-prep", nil, e.CookA); w.Code != 429 {
		t.Fatalf("cap: %d %s", w.Code, w.Body)
	}
}

func TestUnreadableCoverLetterIsNotCounted(t *testing.T) {
	unreadableIsNotCounted(t, "cover-letter")
}

func TestUnreadableInterviewPrepIsNotCounted(t *testing.T) {
	unreadableIsNotCounted(t, "interview-prep")
}

func unreadableIsNotCounted(t *testing.T, route string) {
	t.Helper()
	e := setup(t, &provider{answer: `"nope"`}, 1)
	f := seed(t, e)
	path := "/api/jobs/" + f.job + "/" + route
	if w := apitest.Do(t, e.H, "POST", path, nil, e.CookA); w.Code != 502 {
		t.Fatalf("unreadable answer: %d %s", w.Code, w.Body)
	}
	if w := apitest.Do(t, e.H, "POST", path, nil, e.CookA); w.Code == 429 {
		t.Fatalf("an unreadable answer must not use the daily allowance: %d %s", w.Code, w.Body)
	}
}
