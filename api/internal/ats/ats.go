// Package ats measures how a resume's PDF text covers a job's keywords.
package ats

import (
	_ "embed"
	"strings"
	"unicode"

	"jobbi/api/internal/profile"
)

// JobAnalysis is what the AI extracts from a job description.
type JobAnalysis struct {
	Required     []string      `json:"required"`
	NiceToHave   []string      `json:"niceToHave"`
	Requirements []Requirement `json:"requirements"`
}

type Requirement struct {
	Text     string `json:"text"`
	Required bool   `json:"required"`
}

type CoverageResult struct {
	Matched []string `json:"matched"`
	Missing []string `json:"missing"`
	Total   int      `json:"total"`
}

// Normalize makes "Node.js", "NodeJS" and "node js" compare equal.
func Normalize(term string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(term) {
		switch r {
		case ' ', '.', '-', '/', '_':
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

func isSep(r rune) bool {
	// '/' and '-' split words ("React/TypeScript", "AWS-hosted"); matches() rejoins "CI/CD".
	if r == '#' || r == '+' || r == '.' || r == '_' {
		return false
	}
	return unicode.IsSpace(r) || unicode.IsPunct(r) || unicode.IsSymbol(r)
}

func tokens(text string) []string {
	var out []string
	for _, f := range strings.FieldsFunc(text, isSep) {
		f = strings.Trim(f, ".-/_")
		if n := Normalize(f); n != "" {
			out = append(out, n)
		}
	}
	return out
}

// matches reports whether the keyword appears as one or more whole tokens.
// A trailing version number is allowed: "HTML" matches "HTML5".
func matches(toks []string, kw string) bool {
	k := Normalize(kw)
	if k == "" {
		return false
	}
	for i := range toks {
		joined := ""
		for j := i; j < len(toks) && j < i+4; j++ {
			joined += toks[j]
			if joined == k || (strings.HasPrefix(joined, k) && allDigits(joined[len(k):])) {
				return true
			}
			if len(joined) >= len(k)+4 {
				break
			}
		}
	}
	return false
}

func allDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// Coverage checks each job keyword (required, then nice-to-have) against the
// PDF text. Keywords keep the job's spelling.
func Coverage(a JobAnalysis, pdfText string) CoverageResult {
	toks := tokens(pdfText)
	res := CoverageResult{Matched: []string{}, Missing: []string{}}
	seen := map[string]bool{}
	for _, kw := range append(append([]string{}, a.Required...), a.NiceToHave...) {
		n := Normalize(kw)
		if n == "" || seen[n] {
			continue
		}
		seen[n] = true
		res.Total++
		if matches(toks, kw) {
			res.Matched = append(res.Matched, kw)
		} else {
			res.Missing = append(res.Missing, kw)
		}
	}
	return res
}

//go:embed common_terms.txt
var commonTerms string

// CommonTerms is a list of common tech/IT skill names used by the honesty check.
func CommonTerms() []string {
	var out []string
	for _, l := range strings.Split(commonTerms, "\n") {
		if l = strings.TrimSpace(l); l != "" {
			out = append(out, l)
		}
	}
	return out
}

// Vocabulary is every skill term the honesty check looks for in a draft.
func Vocabulary(p profile.Profile, a JobAnalysis, common []string) []string {
	seen := map[string]bool{}
	var out []string
	add := func(list []string) {
		for _, t := range list {
			if n := Normalize(t); n != "" && !seen[n] {
				seen[n] = true
				out = append(out, t)
			}
		}
	}
	add(p.AllSkills())
	add(a.Required)
	add(a.NiceToHave)
	add(common)
	return out
}

// Mentions reports whether text names term as a whole word or phrase.
// Very short terms ("Go", "R", "C") must match case-sensitively, so "go to
// market" doesn't count as Go.
func Mentions(text, term string) bool {
	if len(Normalize(term)) <= 2 {
		for _, f := range strings.FieldsFunc(text, isSep) {
			if strings.Trim(f, ".-/_") == term {
				return true
			}
		}
		return false
	}
	return matches(tokens(text), term)
}
