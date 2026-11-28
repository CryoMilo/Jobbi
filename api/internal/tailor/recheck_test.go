package tailor

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"jobbi/api/internal/ai"
	"jobbi/api/internal/ats"
	"jobbi/api/internal/profile"
)

func recheckInput(t *testing.T, edit func(*profile.Profile)) RecheckInput {
	r := fixture(t)
	if edit != nil {
		edit(&r)
	}
	return RecheckInput{Resume: r, Profile: fixture(t), Analysis: ats.JobAnalysis{Required: []string{"React", "Kubernetes"}}}
}

func TestRecheckCleanEdit(t *testing.T) {
	in := recheckInput(t, func(r *profile.Profile) { r.Summary = "Frontend developer who builds React apps." })
	res, err := newService(&ai.Fake{}).Recheck(context.Background(), in)
	require.NoError(t, err)
	require.Empty(t, res.Violations)
	require.Equal(t, "Frontend developer who builds React apps.", res.Resume.Summary)
	require.Equal(t, []string{"React"}, res.Coverage.Matched)
	require.NotEmpty(t, res.PDF)
}

func TestRecheckFlagsInventedSkill(t *testing.T) {
	in := recheckInput(t, func(r *profile.Profile) { r.Summary += " Kubernetes expert." })
	res, err := newService(&ai.Fake{}).Recheck(context.Background(), in)
	require.NoError(t, err)
	require.Len(t, res.Violations, 1)
}

func TestRecheckKeepsContact(t *testing.T) {
	in := recheckInput(t, func(r *profile.Profile) { r.Contact.Email = "fake@example.com" })
	res, err := newService(&ai.Fake{}).Recheck(context.Background(), in)
	require.NoError(t, err)
	require.Equal(t, "mai@example.com", res.Resume.Contact.Email)
}

func TestRecheckRejectsEmptyResume(t *testing.T) {
	in := recheckInput(t, func(r *profile.Profile) { r.Experience, r.Projects = nil, nil })
	_, err := newService(&ai.Fake{}).Recheck(context.Background(), in)
	require.ErrorIs(t, err, ErrInvalidResume)
}

func TestProofreadAppliesFixesAndRechecks(t *testing.T) {
	fixed := fixture(t)
	fixed.Summary = "Frontend developer with 3+ years of experience."
	f := &ai.Fake{ProofreadResult: ai.ProofreadResult{Resume: fixed, Changes: []string{`"experiance" → "experience"`}}}
	in := recheckInput(t, func(r *profile.Profile) { r.Summary = "Frontend developer with 3+ years of experiance." })
	res, changes, err := newService(f).Proofread(context.Background(), "k", in)
	require.NoError(t, err)
	require.Equal(t, fixed.Summary, res.Resume.Summary)
	require.Equal(t, []string{`"experiance" → "experience"`}, changes)
	require.Empty(t, res.Violations)
}
