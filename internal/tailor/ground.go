package tailor

import (
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/offerbase/offerbase/internal/evidence"
)

// Raw is the model's answer before grounding.
type Raw struct {
	Summary    string `json:"summary"`
	Experience []struct {
		RoleEvidenceID string `json:"role_evidence_id"`
		Bullets        []struct {
			Text        string   `json:"text"`
			EvidenceIDs []string `json:"evidence_ids"`
		} `json:"bullets"`
	} `json:"experience"`
	Skills               []string `json:"skills"`
	EducationEvidenceIDs []string `json:"education_evidence_ids"`
}

var digits = regexp.MustCompile(`\p{Nd}+`)

// Ground keeps only what the server can trace to the given verified evidence (the items sent to the model):
//   - evidence ids must be in ev; a bullet without a valid id is dropped;
//   - every digit group in a bullet must appear in one of its cited items, and every capitalised word
//     (a name: employer, product, tool) that does not start a sentence must appear in its cited items;
//   - role_evidence_id must be a "role" item (title from the record), otherwise the bullets attach to no role;
//   - skills must appear (case-insensitive, whole word) in some evidence text; education ids must be "education" items;
//   - the summary must fit 600 characters, use no digits and no capitalised names absent from the evidence
//     (or from context: the job title and company and the candidate's name and headline), else it is dropped;
//   - at most 8 roles × 6 bullets of at most 300 characters.
//
// It returns the grounded content and how many items of each kind were dropped.
func Ground(raw Raw, ev []evidence.Item, context string) (Content, map[string]int) {
	items := byID(ev)
	dropped := map[string]int{}
	out := Content{Experience: []Group{}, Skills: []string{}, Education: []Ref{}}

	var all strings.Builder
	for _, it := range ev {
		all.WriteString(text(it) + "\n")
	}
	allText := all.String()

	summary := strings.TrimSpace(raw.Summary)
	switch {
	case summary == "":
	case len([]rune(summary)) > maxSummary || !numbersIn(summary, allText) || !namesIn(summary, allText+" "+context):
		dropped["summary"]++
	default:
		out.Summary = summary
	}

	// Bullets go under the job their evidence belongs to (the evidence's parent role), not wherever the model
	// put them; the model's role is only a fallback. Roles merge, duplicates and role-only filler are dropped.
	var order []string // role id, "" = no role, in order of first appearance
	groups := map[string]*Group{}
	group := func(role *Ref) *Group {
		key := ""
		if role != nil {
			key = role.ID
		}
		if g, ok := groups[key]; ok {
			return g
		}
		if len(order) == maxRoles {
			return nil
		}
		order = append(order, key)
		groups[key] = &Group{Role: role, Bullets: []Bullet{}}
		return groups[key]
	}
	roleRef := func(id string) *Ref {
		if it, ok := items[norm(id)]; ok && it.Kind == "role" {
			return &Ref{ID: it.ID, Title: it.Title}
		}
		return nil
	}
	seen := map[string]bool{}
	for _, g := range raw.Experience {
		modelRole := roleRef(g.RoleEvidenceID)
		if modelRole == nil && strings.TrimSpace(g.RoleEvidenceID) != "" {
			dropped["roles"]++
		}
		if modelRole != nil && group(modelRole) == nil {
			dropped["roles"]++
		}
		for _, b := range g.Bullets {
			t := strings.Join(strings.Fields(b.Text), " ")
			var ids []string
			var cited strings.Builder
			var role *Ref
			onlyRoles, roleTitles := true, ""
			for _, id := range b.EvidenceIDs {
				id = norm(id)
				it, ok := items[id]
				if !ok || slices.Contains(ids, id) {
					continue
				}
				ids = append(ids, id)
				cited.WriteString(text(it) + "\n")
				if it.Kind == "role" {
					roleTitles += " " + it.Title
				} else {
					onlyRoles = false
					if role == nil && it.ParentID != nil {
						role = roleRef(*it.ParentID)
					}
				}
			}
			if role == nil {
				role = modelRole
			}
			if t == "" || len([]rune(t)) > maxBullet || len(ids) == 0 || (onlyRoles && restatesTitle(t, roleTitles)) || seen[strings.ToLower(t)] ||
				!numbersIn(t, cited.String()) || !namesIn(t, cited.String()) {
				dropped["bullets"]++
				continue
			}
			dst := group(role)
			if dst == nil || len(dst.Bullets) == maxBullets {
				dropped["bullets"]++
				continue
			}
			seen[strings.ToLower(t)] = true
			dst.Bullets = append(dst.Bullets, Bullet{Text: t, EvidenceIDs: ids})
		}
	}
	for _, key := range order {
		if g := groups[key]; g.Role != nil || len(g.Bullets) > 0 {
			out.Experience = append(out.Experience, *g)
		}
	}

	lowerAll := strings.ToLower(allText)
	for _, sk := range raw.Skills {
		sk = strings.TrimSpace(sk)
		if sk == "" || len([]rune(sk)) > maxSkill || len(out.Skills) == maxSkills || !wordIn(strings.ToLower(sk), lowerAll) ||
			slices.ContainsFunc(out.Skills, func(s string) bool { return strings.EqualFold(s, sk) }) {
			dropped["skills"]++
			continue
		}
		out.Skills = append(out.Skills, sk)
	}

	for _, id := range raw.EducationEvidenceIDs {
		it, ok := items[norm(id)]
		if !ok || it.Kind != "education" || len(out.Education) == maxEducation ||
			slices.ContainsFunc(out.Education, func(r Ref) bool { return r.ID == it.ID }) {
			dropped["education"]++
			continue
		}
		out.Education = append(out.Education, Ref{ID: it.ID, Title: it.Title})
	}
	return out, dropped
}

// restatesTitle reports whether a bullet only repeats a job title ("Worked as Engineer at Acme"): every
// word is in the cited role titles or is filler. Such bullets add nothing to a resume.
func restatesTitle(bullet, titles string) bool {
	have := map[string]bool{"worked": true, "working": true, "work": true, "as": true, "at": true, "a": true, "an": true,
		"the": true, "served": true, "employed": true, "role": true, "position": true, "in": true, "for": true}
	for _, w := range words(strings.ToLower(titles)) {
		have[w] = true
	}
	for _, w := range words(strings.ToLower(bullet)) {
		if !have[w] {
			return false
		}
	}
	return true
}

func norm(id string) string { return strings.ToLower(strings.TrimSpace(id)) }

func text(it evidence.Item) string { return it.Title + "\n" + it.Body }

// numbersIn reports whether every digit group in s is a digit group of source (so "5" does not match "15").
func numbersIn(s, source string) bool {
	have := map[string]bool{}
	for _, d := range digits.FindAllString(source, -1) {
		have[d] = true
	}
	for _, d := range digits.FindAllString(s, -1) {
		if !have[d] {
			return false
		}
	}
	return true
}

// namesIn reports whether every capitalised word of s that does not start a sentence appears in source
// (case-insensitive). Capitalised words are where invented employers, products and tools show up.
// shortcut: lowercase tool names ("kubernetes") pass this check; the citation and number rules still apply.
func namesIn(s, source string) bool {
	have := map[string]bool{}
	for _, w := range words(source) {
		have[strings.ToLower(w)] = true
	}
	start := true
	for _, f := range strings.Fields(s) {
		for i, w := range words(f) {
			if !(start && i == 0) && len(w) > 1 && unicode.IsUpper([]rune(w)[0]) && !have[strings.ToLower(w)] {
				return false
			}
		}
		start = strings.ContainsRune(".!?:;•", lastRune(f))
	}
	return true
}

// words splits s into words of letters, digits, '+' and '#' (so C++ and C# survive).
func words(s string) []string {
	return strings.FieldsFunc(s, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '+' && r != '#'
	})
}

// wordIn reports whether w occurs in s (both lowercased) with no letter or digit right before or after it.
func wordIn(w, s string) bool {
	for i := 0; ; {
		j := strings.Index(s[i:], w)
		if j < 0 {
			return false
		}
		j += i
		before, after := rune(' '), rune(' ')
		if j > 0 {
			before = lastRune(s[:j])
		}
		if end := j + len(w); end < len(s) {
			after, _ = utf8.DecodeRuneInString(s[end:])
		}
		if !isWordRune(before) && !isWordRune(after) {
			return true
		}
		i = j + 1
	}
}

func lastRune(s string) rune { r, _ := utf8.DecodeLastRuneInString(s); return r }

func isWordRune(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }
