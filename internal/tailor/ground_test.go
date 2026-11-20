package tailor

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/offerbase/offerbase/internal/evidence"
)

const (
	role1 = "00000000-0000-4000-8000-000000000001"
	ach1  = "00000000-0000-4000-8000-000000000002"
	skGo  = "00000000-0000-4000-8000-000000000003"
	edu1  = "00000000-0000-4000-8000-000000000004"
	other = "00000000-0000-4000-8000-0000000000ff" // unverified or another owner's: never in the allowed list
)

var testEvidence = []evidence.Item{
	{ID: role1, Kind: "role", Title: "Backend Engineer at Acme", Body: "Built payment APIs in Go serving 2 million users."},
	{ID: ach1, Kind: "achievement", Title: "Cut p99 latency by 40%", Body: "Rewrote the Postgres query layer."},
	{ID: skGo, Kind: "skill", Title: "Go", Body: "C++ and gRPC too"},
	{ID: edu1, Kind: "education", Title: "BSc Computer Science, University of Leeds"},
}

func raw(t *testing.T, s string) Raw {
	t.Helper()
	var r Raw
	if err := json.Unmarshal([]byte(s), &r); err != nil {
		t.Fatal(err)
	}
	return r
}

func TestGround(t *testing.T) {
	r := raw(t, `{"summary":"Backend engineer who builds Go services for Acme.",
	"experience":[
	 {"role_evidence_id":"`+role1+`","bullets":[
	  {"text":"Built payment  APIs in Go for 2 million users","evidence_ids":["`+role1+`"]},
	  {"text":"Cut latency by 60%","evidence_ids":["`+ach1+`"]},
	  {"text":"Served 2 million users","evidence_ids":["`+ach1+`"]},
	  {"text":"Led the payments team at Google","evidence_ids":["`+role1+`"]},
	  {"text":"Rewrote the Postgres query layer","evidence_ids":[]},
	  {"text":"Rewrote the Postgres query layer","evidence_ids":["`+other+`","not-an-id"]},
	  {"text":"   ","evidence_ids":["`+role1+`"]},
	  {"text":"Rewrote the Postgres query layer, cutting p99 latency by 40%","evidence_ids":["`+strings.ToUpper(ach1)+`","`+other+`","`+ach1+`"]}]},
	 {"role_evidence_id":"`+ach1+`","bullets":[{"text":"Cut p99 latency by 40%","evidence_ids":["`+ach1+`"]}]},
	 {"role_evidence_id":"invented","bullets":[]}],
	"skills":["Go","go","Kubernetes","Postgres","SQL","C++"," "],
	"education_evidence_ids":["`+edu1+`","`+role1+`","`+other+`","`+edu1+`"]}`)
	c, dropped := Ground(r, testEvidence, "Senior Go Engineer Globex")

	if c.Summary != "Backend engineer who builds Go services for Acme." {
		t.Errorf("summary: %q", c.Summary)
	}
	if len(c.Experience) != 2 {
		t.Fatalf("experience: %+v", c.Experience)
	}
	g := c.Experience[0]
	if g.Role == nil || g.Role.ID != role1 || g.Role.Title != "Backend Engineer at Acme" || len(g.Bullets) != 2 ||
		g.Bullets[0].Text != "Built payment APIs in Go for 2 million users" ||
		strings.Join(g.Bullets[1].EvidenceIDs, ",") != ach1 {
		t.Errorf("first role: %+v", g)
	}
	if g := c.Experience[1]; g.Role != nil || len(g.Bullets) != 1 {
		t.Errorf("non-role id must detach the bullets from any role: %+v", g)
	}
	if strings.Join(c.Skills, ",") != "Go,Postgres,C++" {
		t.Errorf("skills: %v", c.Skills)
	}
	if len(c.Education) != 1 || c.Education[0].ID != edu1 || c.Education[0].Title != testEvidence[3].Title {
		t.Errorf("education: %+v", c.Education)
	}
	want := map[string]int{"bullets": 6, "roles": 2, "skills": 4, "education": 3}
	for k, v := range want {
		if dropped[k] != v {
			t.Errorf("dropped[%s] = %d, want %d (%v)", k, dropped[k], v, dropped)
		}
	}
}

func TestGroundSummary(t *testing.T) {
	for summary, keep := range map[string]bool{
		"Go engineer who served 2 million users.":          true,
		"Go engineer with 10 years of experience.":         false, // invented number
		"Former Google engineer.":                          false, // invented employer
		"Go engineer applying to Globex.":                  true,  // the job's company is context, not a claim
		strings.Repeat("Go engineer. ", 50):                false, // over 600 characters
		"Experienced engineer. Reduced latency with Go.":   true,  // sentence starts are not names
		"Experienced engineer: Delivered Kubernetes tools": false,
	} {
		c, d := Ground(Raw{Summary: summary}, testEvidence, "Senior Go Engineer Globex")
		if (c.Summary != "") != keep || (d["summary"] == 1) == keep {
			t.Errorf("summary %q: kept=%v dropped=%v, want kept=%v", summary, c.Summary != "", d, keep)
		}
	}
}

func TestGroundCaps(t *testing.T) {
	// 9 distinct jobs, each with 7 distinct short bullets (from the job's own body) and one too-long bullet.
	ev := []evidence.Item{}
	var groups []string
	for i := 0; i < 9; i++ {
		id := fmt.Sprintf("00000000-0000-4000-8000-1000000000%02d", i)
		ev = append(ev, evidence.Item{ID: id, Kind: "role", Title: fmt.Sprintf("Engineer at Co%d", i), Body: "Built payment APIs and tools"})
		var bs []string
		for j := 0; j < 7; j++ {
			bs = append(bs, fmt.Sprintf(`{"text":"Built payment APIs %c%c","evidence_ids":["%s"]}`, 'a'+rune(i), 'a'+rune(j), id))
		}
		bs = append(bs, `{"text":"`+strings.Repeat("a", 301)+`","evidence_ids":["`+id+`"]}`)
		groups = append(groups, `{"role_evidence_id":"`+id+`","bullets":[`+strings.Join(bs, ",")+`]}`)
	}
	var r Raw
	if err := json.Unmarshal([]byte(`{"experience":[`+strings.Join(groups, ",")+`]}`), &r); err != nil {
		t.Fatal(err)
	}
	c, d := Ground(r, ev, "")
	if len(c.Experience) != maxRoles || d["roles"] != 1 {
		t.Fatalf("roles: %d kept, dropped %v", len(c.Experience), d)
	}
	for _, g := range c.Experience {
		if len(g.Bullets) != maxBullets {
			t.Fatalf("bullets per role: %d", len(g.Bullets))
		}
	}
}

// Real-model failure modes: bullets filed under the wrong job, "Worked as <title>" filler, a role listed twice.
func TestGroundRegroupsByParentRole(t *testing.T) {
	north, contoso := "00000000-0000-4000-8000-200000000001", "00000000-0000-4000-8000-200000000002"
	lat, api := "00000000-0000-4000-8000-200000000003", "00000000-0000-4000-8000-200000000004"
	ev := []evidence.Item{
		{ID: north, Kind: "role", Title: "Senior Software Engineer at Northwind Payments"},
		{ID: contoso, Kind: "role", Title: "Software Engineer at Contoso Analytics"},
		{ID: lat, Kind: "achievement", ParentID: &north, Title: "Cut p95 API latency from 420 ms to 180 ms"},
		{ID: api, Kind: "achievement", ParentID: &contoso, Title: "Designed REST and gRPC APIs for event ingestion"},
	}
	r := raw(t, `{"experience":[
	 {"role_evidence_id":"`+contoso+`","bullets":[
	  {"text":"Worked as Software Engineer at Contoso Analytics","evidence_ids":["`+contoso+`"]},
	  {"text":"Cut p95 API latency from 420 ms to 180 ms","evidence_ids":["`+lat+`"]},
	  {"text":"Designed REST and gRPC APIs for event ingestion","evidence_ids":["`+api+`"]}]},
	 {"role_evidence_id":"`+contoso+`","bullets":[
	  {"text":"Designed REST and gRPC APIs for event ingestion","evidence_ids":["`+api+`"]}]}]}`)
	c, d := Ground(r, ev, "")
	if len(c.Experience) != 2 {
		t.Fatalf("want 2 roles (merged, regrouped): %+v", c.Experience)
	}
	byRole := map[string][]string{}
	for _, g := range c.Experience {
		for _, b := range g.Bullets {
			byRole[g.Role.Title] = append(byRole[g.Role.Title], b.Text)
		}
	}
	if got := byRole["Senior Software Engineer at Northwind Payments"]; len(got) != 1 || got[0] != "Cut p95 API latency from 420 ms to 180 ms" {
		t.Errorf("Northwind bullet must follow its evidence's parent role: %v", byRole)
	}
	if got := byRole["Software Engineer at Contoso Analytics"]; len(got) != 1 {
		t.Errorf("Contoso: filler and duplicate must be dropped: %v", got)
	}
	if d["bullets"] != 2 {
		t.Errorf("dropped: %v", d)
	}
}

func TestWordIn(t *testing.T) {
	for _, c := range []struct {
		w, s string
		want bool
	}{
		{"go", "go and sql", true},
		{"go", "google", false},
		{"sql", "postgresql", false},
		{"c++", "c++ and go", true},
		{"c#", "c#, java", true},
		{"node.js", "used node.js daily", true},
		{"java", "javascript", false},
	} {
		if got := wordIn(c.w, c.s); got != c.want {
			t.Errorf("wordIn(%q, %q) = %v", c.w, c.s, got)
		}
	}
}

func TestNumbersIn(t *testing.T) {
	if !numbersIn("served 2 million", "2 million users") || numbersIn("served 15 users", "5 users") ||
		numbersIn("in 2019", "2 million") || !numbersIn("no numbers", "") {
		t.Fatal("numbersIn")
	}
}
