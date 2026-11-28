// Package tailor runs the tailoring flow and the deterministic honesty
// guardrail that checks every AI draft against the user's confirmed profile.
package tailor

import (
	"fmt"
	"regexp"
	"strings"

	"jobbi/api/internal/ats"
	"jobbi/api/internal/profile"
)

type Violation struct {
	Section string `json:"section"`
	Line    string `json:"line"`
	Reason  string `json:"reason"`
}

type field struct {
	section string
	text    string
	skills  bool // a skills list, where "familiar" skills are allowed
}

func fields(p profile.Profile) []field {
	var out []field
	add := func(sec, text string, skills bool) {
		if strings.TrimSpace(text) != "" {
			out = append(out, field{sec, text, skills})
		}
	}
	add("headline", p.Headline, false)
	add("summary", p.Summary, false)
	for i, g := range p.Skills {
		add(fmt.Sprintf("skills[%d]", i), strings.Join(g.Items, ", "), true)
	}
	for i, e := range p.Experience {
		for j, b := range e.Bullets {
			add(fmt.Sprintf("experience[%d].bullets[%d]", i, j), b, false)
		}
	}
	for i, pr := range p.Projects {
		add(fmt.Sprintf("projects[%d].stack", i), strings.Join(pr.Stack, ", "), true)
		for j, b := range pr.Bullets {
			add(fmt.Sprintf("projects[%d].bullets[%d]", i, j), b, false)
		}
	}
	for i, ed := range p.Education {
		add(fmt.Sprintf("education[%d]", i), strings.Join(append([]string{ed.Degree, ed.School, ed.GPA}, ed.Notes...), "; "), false)
	}
	for i, a := range p.Additional {
		add(fmt.Sprintf("additional[%d]", i), a, false)
	}
	return out
}

// sourceText is everything the user confirmed, including the fact bank and dates.
func sourceText(p profile.Profile) string {
	parts := []string{p.Contact.Location}
	for _, f := range fields(p) {
		parts = append(parts, f.text)
	}
	for _, e := range p.Experience {
		parts = append(parts, e.Company, e.Title, e.Location, e.Start, e.End)
	}
	for _, pr := range p.Projects {
		parts = append(parts, pr.Name)
	}
	for _, ed := range p.Education {
		parts = append(parts, ed.Location, ed.End)
	}
	parts = append(parts, p.FactBank...)
	return strings.Join(parts, "\n")
}

var numberRe = regexp.MustCompile(`\d+(?:[.,]\d+)?`)

func normPhrase(s string) string {
	s = strings.ToLower(strings.NewReplacer("-", " ", "_", " ", "/", " ").Replace(s))
	return " " + strings.Join(strings.Fields(s), " ") + " "
}

// Check returns every place the draft says something the source profile
// doesn't support (spec §7.3).
func Check(draft, source profile.Profile, rules profile.HonestyRules, vocab []string) []Violation {
	src := sourceText(source)
	srcNums := map[string]bool{}
	for _, n := range numberRe.FindAllString(src, -1) {
		srcNums[n] = true
	}
	allowed := func(term string) bool {
		if ats.Mentions(src, term) {
			return true
		}
		for _, s := range rules.Synonyms {
			if ats.Normalize(s.JobTerm) == ats.Normalize(term) && ats.Mentions(src, s.ProfileSkill) {
				return true
			}
		}
		return false
	}

	var out []Violation
	for _, f := range fields(draft) {
		for _, term := range vocab {
			if ats.Mentions(f.text, term) && !allowed(term) {
				out = append(out, Violation{f.section, f.text, fmt.Sprintf("%q isn't in your profile", term)})
			}
		}
		for _, n := range numberRe.FindAllString(f.text, -1) {
			if !srcNums[n] {
				out = append(out, Violation{f.section, f.text, fmt.Sprintf("the number %s isn't in your profile", n)})
			}
		}
		for _, b := range rules.BannedPhrases {
			if strings.TrimSpace(b) != "" && strings.Contains(normPhrase(f.text), normPhrase(b)) {
				out = append(out, Violation{f.section, f.text, fmt.Sprintf("%q is on your honesty list", b)})
			}
		}
		if !f.skills {
			for skill, c := range rules.SkillConfidence {
				if c == profile.Familiar && ats.Mentions(f.text, skill) {
					out = append(out, Violation{f.section, f.text, fmt.Sprintf("%q is marked familiar, so it belongs only in your skills list", skill)})
				}
			}
		}
	}

	for i, e := range draft.Experience {
		sec := fmt.Sprintf("experience[%d]", i)
		var match *profile.Experience
		for k := range source.Experience {
			if source.Experience[k].Company == e.Company {
				match = &source.Experience[k]
				break
			}
		}
		line := e.Title + ", " + e.Company
		switch {
		case match == nil:
			out = append(out, Violation{sec, line, fmt.Sprintf("%q isn't a company in your profile", e.Company)})
		case match.Title != e.Title:
			out = append(out, Violation{sec, line, fmt.Sprintf("title changed from %q", match.Title)})
		case match.Start != e.Start || match.End != e.End:
			out = append(out, Violation{sec, line, fmt.Sprintf("dates changed from %s – %s", match.Start, match.End)})
		}
	}
	for i, ed := range draft.Education {
		ok := false
		for _, s := range source.Education {
			ok = ok || (s.Degree == ed.Degree && s.School == ed.School && s.End == ed.End)
		}
		if !ok {
			out = append(out, Violation{fmt.Sprintf("education[%d]", i), ed.Degree + ", " + ed.School, "degree, school or date isn't in your profile"})
		}
	}
	for i, pr := range draft.Projects {
		ok := false
		for _, s := range source.Projects {
			ok = ok || s.Name == pr.Name
		}
		if !ok {
			out = append(out, Violation{fmt.Sprintf("projects[%d]", i), pr.Name, fmt.Sprintf("%q isn't a project in your profile", pr.Name)})
		}
	}
	return out
}
