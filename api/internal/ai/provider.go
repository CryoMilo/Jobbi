// Package ai talks to the user's AI provider. The key is passed per call and
// never stored, logged or included in errors.
package ai

import (
	"context"
	"errors"

	"jobbi/api/internal/ats"
	"jobbi/api/internal/profile"
)

var (
	ErrInvalidKey  = errors.New("the AI provider rejected the key")
	ErrQuota       = errors.New("the AI provider's quota or rate limit was hit")
	ErrBadResponse = errors.New("the AI provider returned an unusable response")
	ErrBusy        = errors.New("the AI provider is overloaded right now")
)

// FitVerdict is the honest "should you apply" judgment for one job.
type FitVerdict struct {
	Level         string   `json:"level"` // strong | good | stretch | long_shot
	Reason        string   `json:"reason"`
	Met           []string `json:"met"`
	Partial       []string `json:"partial"`
	Missing       []string `json:"missing"`
	RequiredMet   int      `json:"requiredMet"`
	RequiredTotal int      `json:"requiredTotal"`
}

type TailorRequest struct {
	Profile   profile.Profile
	Rules     profile.HonestyRules
	Analysis  ats.JobAnalysis
	Intensity string   // strict | balanced | stretch
	Feedback  []string // guardrail violations to fix on a retry
}

type TailorDraft struct {
	Resume   profile.Profile   `json:"resume"`
	Synonyms []profile.Synonym `json:"synonyms"`
}

// ProofreadResult is the resume with spelling and typos fixed, plus a list of what changed.
type ProofreadResult struct {
	Resume  profile.Profile `json:"resume"`
	Changes []string        `json:"changes"`
}

type Provider interface {
	Analyze(ctx context.Context, key, jobDescription string) (ats.JobAnalysis, error)
	Fit(ctx context.Context, key string, a ats.JobAnalysis, p profile.Profile, r profile.HonestyRules) (FitVerdict, error)
	Tailor(ctx context.Context, key string, req TailorRequest) (TailorDraft, error)
	Proofread(ctx context.Context, key string, resume profile.Profile) (ProofreadResult, error)
	ExtractProfile(ctx context.Context, key, resumeText string) (profile.Profile, error)
	Questions(ctx context.Context, key string, p profile.Profile) ([]Question, error)
	ApplyAnswers(ctx context.Context, key string, p profile.Profile, answers []Answer) (CheckupResult, error)
}
