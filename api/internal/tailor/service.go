package tailor

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"jobbi/api/internal/ai"
	"jobbi/api/internal/ats"
	"jobbi/api/internal/pdf"
	"jobbi/api/internal/profile"
)

const MaxJobChars = 20000

var (
	ErrJobTooLong    = errors.New("job description is over 20,000 characters")
	ErrBadIntensity  = errors.New("intensity must be strict, balanced or stretch")
	ErrInvalidResume = errors.New("the edited resume is missing required parts")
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

	out, err := s.finish(ctx, analysis, draft.Resume)
	if err != nil {
		return RunResult{}, err
	}
	out.Fit, out.Synonyms, out.Violations = fit, draft.Synonyms, violations
	return out, nil
}

// finish renders the resume and measures it the way an ATS reads it.
func (s Service) finish(ctx context.Context, analysis ats.JobAnalysis, resume profile.Profile) (RunResult, error) {
	b, err := s.PDF.Render(ctx, resume)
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
	return RunResult{Analysis: analysis, Resume: resume, Coverage: ats.Coverage(analysis, text), PDF: b, Pages: pages}, nil
}

// RecheckInput is a resume the user edited (or the AI proofread), checked
// against the profile version and job analysis the tailoring was made from.
type RecheckInput struct {
	Resume   profile.Profile
	Profile  profile.Profile
	Rules    profile.HonestyRules
	Analysis ats.JobAnalysis
	Synonyms []profile.Synonym
}

// Recheck runs the honesty check on an edited resume and re-renders it.
func (s Service) Recheck(ctx context.Context, in RecheckInput) (RunResult, error) {
	in.Resume.Contact = in.Profile.Contact // contact details are never edited here
	if err := in.Resume.Validate(); err != nil {
		return RunResult{}, fmt.Errorf("%w: %v", ErrInvalidResume, err)
	}
	rules := in.Rules
	rules.Synonyms = append(append([]profile.Synonym{}, rules.Synonyms...), in.Synonyms...)
	violations := Check(in.Resume, in.Profile, rules, ats.Vocabulary(in.Profile, in.Analysis, ats.CommonTerms()))
	out, err := s.finish(ctx, in.Analysis, in.Resume)
	if err != nil {
		return RunResult{}, err
	}
	out.Violations, out.Synonyms = violations, in.Synonyms
	return out, nil
}

// Proofread asks the AI to fix spelling and typos only, then rechecks the result.
func (s Service) Proofread(ctx context.Context, key string, in RecheckInput) (RunResult, []string, error) {
	pr, err := s.AI.Proofread(ctx, key, in.Resume)
	if err != nil {
		return RunResult{}, nil, err
	}
	in.Resume = pr.Resume
	out, err := s.Recheck(ctx, in)
	if errors.Is(err, ErrInvalidResume) {
		return RunResult{}, nil, fmt.Errorf("%w: proofread %v", ai.ErrBadResponse, err)
	}
	if pr.Changes == nil {
		pr.Changes = []string{}
	}
	return out, pr.Changes, err
}

func (s Service) draft(ctx context.Context, in RunInput, req ai.TailorRequest, vocab []string) (ai.TailorDraft, []Violation, error) {
	d, err := s.AI.Tailor(ctx, in.Key, req)
	if err != nil {
		return d, nil, err
	}
	d.Resume.Contact = in.Profile.Contact // contact details are never rewritten
	if err := d.Resume.Validate(); err != nil {
		return d, nil, fmt.Errorf("%w: draft %v", ai.ErrBadResponse, err)
	}
	d.Synonyms = closeSynonyms(d.Synonyms)
	rules := in.Rules
	rules.Synonyms = append(append([]profile.Synonym{}, rules.Synonyms...), d.Synonyms...)
	return d, Check(d.Resume, in.Profile, rules, vocab), nil
}

// closeSynonyms keeps only AI-proposed synonyms that are spelling variants of
// each other ("RESTful APIs"/"REST APIs", "Postgres"/"PostgreSQL", "Vue"/"Vue.js").
// "Docker"/"R" or "JavaScript"/"Java" must not get past the guardrail.
func closeSynonyms(in []profile.Synonym) []profile.Synonym {
	out := []profile.Synonym{}
	for _, s := range in {
		if ats.Normalize(s.JobTerm) == ats.Normalize(s.ProfileSkill) {
			continue // same word; matching already treats them alike, nothing to show
		}
		if variant(s.JobTerm, s.ProfileSkill) {
			out = append(out, s)
		}
	}
	return out
}

var variantSuffixes = []string{"s", "es", "ful", "js", "ql", "db"}

func variant(a, b string) bool {
	if na, nb := ats.Normalize(a), ats.Normalize(b); na == "" || nb == "" || na == nb {
		return na != "" && na == nb
	}
	wa, wb := strings.Fields(strings.ToLower(a)), strings.Fields(strings.ToLower(b))
	if len(wa) != len(wb) {
		return false
	}
	for i := range wa {
		x, y := ats.Normalize(wa[i]), ats.Normalize(wb[i])
		if len(x) < len(y) {
			x, y = y, x
		}
		if x == y {
			continue
		}
		if len(y) < 3 || !strings.HasPrefix(x, y) || !slices.Contains(variantSuffixes, x[len(y):]) {
			return false
		}
	}
	return true
}
