package tailor

import (
	"context"
	"errors"
	"strings"

	"jobbi/api/internal/ai"
	"jobbi/api/internal/ats"
	"jobbi/api/internal/pdf"
	"jobbi/api/internal/profile"
)

const MaxJobChars = 20000

var (
	ErrJobTooLong   = errors.New("job description is over 20,000 characters")
	ErrBadIntensity = errors.New("intensity must be strict, balanced or stretch")
)

type Service struct {
	AI    ai.Provider
	PDF   pdf.Renderer
	Text  pdf.TextFunc
	Pages pdf.PagesFunc
}

type RunInput struct {
	Key, JobDescription, Intensity string
	Profile                        profile.Profile
	Rules                          profile.HonestyRules
}

type RunResult struct {
	Analysis   ats.JobAnalysis
	Fit        ai.FitVerdict
	Resume     profile.Profile
	Synonyms   []profile.Synonym
	Violations []Violation
	Coverage   ats.CoverageResult
	PDF        []byte
	Pages      int
}

// Run analyzes the job, judges fit, tailors the resume (retrying once if the
// guardrail finds problems), renders the PDF and measures keyword coverage.
func (s Service) Run(ctx context.Context, in RunInput) (RunResult, error) {
	switch in.Intensity {
	case "strict", "balanced", "stretch":
	default:
		return RunResult{}, ErrBadIntensity
	}
	if len(in.JobDescription) > MaxJobChars {
		return RunResult{}, ErrJobTooLong
	}
	analysis, err := s.AI.Analyze(ctx, in.Key, in.JobDescription)
	if err != nil {
		return RunResult{}, err
	}
	fit, err := s.AI.Fit(ctx, in.Key, analysis, in.Profile, in.Rules)
	if err != nil {
		return RunResult{}, err
	}
	vocab := ats.Vocabulary(in.Profile, analysis, ats.CommonTerms())
	req := ai.TailorRequest{Profile: in.Profile, Rules: in.Rules, Analysis: analysis, Intensity: in.Intensity}

	draft, violations, err := s.draft(ctx, in, req, vocab)
	if err != nil {
		return RunResult{}, err
	}
	if len(violations) > 0 {
		for _, v := range violations {
			req.Feedback = append(req.Feedback, v.Section+": "+v.Reason+" — \""+v.Line+"\"")
		}
		if draft, violations, err = s.draft(ctx, in, req, vocab); err != nil {
			return RunResult{}, err
		}
	}

	b, err := s.PDF.Render(ctx, draft.Resume)
	if err != nil {
		return RunResult{}, err
	}
	text, err := s.Text(b)
	if err != nil {
		return RunResult{}, err
	}
	pages, err := s.Pages(b)
	if err != nil {
		return RunResult{}, err
	}
	return RunResult{
		Analysis: analysis, Fit: fit, Resume: draft.Resume, Synonyms: draft.Synonyms,
		Violations: violations, Coverage: ats.Coverage(analysis, text), PDF: b, Pages: pages,
	}, nil
}

func (s Service) draft(ctx context.Context, in RunInput, req ai.TailorRequest, vocab []string) (ai.TailorDraft, []Violation, error) {
	d, err := s.AI.Tailor(ctx, in.Key, req)
	if err != nil {
		return d, nil, err
	}
	d.Resume.Contact = in.Profile.Contact // contact details are never rewritten
	d.Synonyms = closeSynonyms(d.Synonyms)
	rules := in.Rules
	rules.Synonyms = append(append([]profile.Synonym{}, rules.Synonyms...), d.Synonyms...)
	return d, Check(d.Resume, in.Profile, rules, vocab), nil
}

// closeSynonyms keeps only AI-proposed synonyms that are spelling variants of
// each other ("RESTful APIs"/"REST APIs", "Postgres"/"PostgreSQL"). An AI
// claiming "Kubernetes" means "Git" must not get past the guardrail.
func closeSynonyms(in []profile.Synonym) []profile.Synonym {
	out := []profile.Synonym{}
	for _, s := range in {
		a, b := ats.Normalize(s.JobTerm), ats.Normalize(s.ProfileSkill)
		if a == "" || b == "" {
			continue
		}
		if strings.Contains(a, b) || strings.Contains(b, a) || commonPrefix(a, b) >= 4 {
			out = append(out, s)
		}
	}
	return out
}

func commonPrefix(a, b string) int {
	n := 0
	for n < len(a) && n < len(b) && a[n] == b[n] {
		n++
	}
	return n
}
