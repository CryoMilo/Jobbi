package ai

import (
	"context"

	"jobbi/api/internal/ats"
	"jobbi/api/internal/profile"
)

// Fake is a scripted Provider for tests and the e2e environment.
type Fake struct {
	Analysis ats.JobAnalysis
	Verdict  FitVerdict
	Drafts   []TailorDraft // returned in order; the last one repeats
	// ProofreadResult is returned by Proofread; zero value returns the resume unchanged.
	ProofreadResult ProofreadResult
	// Check-up: Extracted is the parsed profile, CheckupQuestions the questions,
	// Applied the result (zero value returns the profile unchanged with a 1-page rule).
	Extracted        profile.Profile
	CheckupQuestions []Question
	Applied          CheckupResult
	Err              error // returned by every call when set

	TailorCalls int
	Requests    []TailorRequest
}

func (f *Fake) Analyze(context.Context, string, string) (ats.JobAnalysis, error) {
	return f.Analysis, f.Err
}

func (f *Fake) Fit(context.Context, string, ats.JobAnalysis, profile.Profile, profile.HonestyRules) (FitVerdict, error) {
	return f.Verdict, f.Err
}

func (f *Fake) Tailor(_ context.Context, _ string, req TailorRequest) (TailorDraft, error) {
	f.TailorCalls++
	f.Requests = append(f.Requests, req)
	if f.Err != nil {
		return TailorDraft{}, f.Err
	}
	if len(f.Drafts) == 0 {
		return TailorDraft{Resume: req.Profile}, nil
	}
	i := f.TailorCalls - 1
	if i >= len(f.Drafts) {
		i = len(f.Drafts) - 1
	}
	return f.Drafts[i], nil
}

func (f *Fake) Proofread(_ context.Context, _ string, r profile.Profile) (ProofreadResult, error) {
	if f.Err != nil {
		return ProofreadResult{}, f.Err
	}
	if f.ProofreadResult.Resume.Contact.FullName == "" && len(f.ProofreadResult.Resume.Experience) == 0 {
		return ProofreadResult{Resume: r, Changes: []string{}}, nil
	}
	return f.ProofreadResult, nil
}
