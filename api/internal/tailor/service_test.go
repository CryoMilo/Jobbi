package tailor

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"jobbi/api/internal/ai"
	"jobbi/api/internal/ats"
	"jobbi/api/internal/profile"
)

type fakeRenderer struct{}

func (fakeRenderer) Render(_ context.Context, r profile.Profile) ([]byte, error) {
	return []byte("%PDF " + r.Summary + " " + strings.Join(r.AllSkills(), ", ")), nil
}

func newService(f *ai.Fake) Service {
	return Service{
		AI:    f,
		PDF:   fakeRenderer{},
		Text:  func(b []byte) (string, error) { return string(b), nil },
		Pages: func([]byte) (int, error) { return 1, nil },
	}
}

func input(t *testing.T) RunInput {
	return RunInput{Key: "k", JobDescription: "We need React and Kubernetes.", Intensity: "balanced", Profile: fixture(t)}
}

func TestRunRetriesOnViolation(t *testing.T) {
	bad, good := fixture(t), fixture(t)
	bad.Summary += " Kubernetes expert."
	f := &ai.Fake{
		Analysis: ats.JobAnalysis{Required: []string{"React", "Kubernetes"}},
		Verdict:  ai.FitVerdict{Level: "good"},
		Drafts:   []ai.TailorDraft{{Resume: bad}, {Resume: good}},
	}
	res, err := newService(f).Run(context.Background(), input(t))
	require.NoError(t, err)
	require.Empty(t, res.Violations)
	require.Equal(t, 2, f.TailorCalls)
	require.NotEmpty(t, f.Requests[1].Feedback)
	require.Equal(t, []string{"React"}, res.Coverage.Matched)
	require.Equal(t, []string{"Kubernetes"}, res.Coverage.Missing)
	require.Equal(t, "good", res.Fit.Level)
	require.Equal(t, 1, res.Pages)
}

func TestRunKeepsViolations(t *testing.T) {
	bad := fixture(t)
	bad.Summary += " Kubernetes expert."
	f := &ai.Fake{Analysis: ats.JobAnalysis{Required: []string{"Kubernetes"}}, Drafts: []ai.TailorDraft{{Resume: bad}}}
	res, err := newService(f).Run(context.Background(), input(t))
	require.NoError(t, err)
	require.Len(t, res.Violations, 1)
	require.Equal(t, 2, f.TailorCalls)
}

func TestRunJobTooLong(t *testing.T) {
	in := input(t)
	in.JobDescription = strings.Repeat("a", 20001)
	_, err := newService(&ai.Fake{}).Run(context.Background(), in)
	require.ErrorIs(t, err, ErrJobTooLong)
}

func TestRunBadIntensity(t *testing.T) {
	in := input(t)
	in.Intensity = "fake-it"
	_, err := newService(&ai.Fake{}).Run(context.Background(), in)
	require.ErrorIs(t, err, ErrBadIntensity)
}

func TestRunAIError(t *testing.T) {
	_, err := newService(&ai.Fake{Err: ai.ErrInvalidKey}).Run(context.Background(), input(t))
	require.ErrorIs(t, err, ai.ErrInvalidKey)
}

func TestRunRejectsUnrelatedSynonym(t *testing.T) {
	d := fixture(t)
	d.Skills[3].Items = append(d.Skills[3].Items, "Kubernetes")
	f := &ai.Fake{
		Analysis: ats.JobAnalysis{Required: []string{"Kubernetes"}},
		Drafts:   []ai.TailorDraft{{Resume: d, Synonyms: []profile.Synonym{{JobTerm: "Kubernetes", ProfileSkill: "Git"}}}},
	}
	res, err := newService(f).Run(context.Background(), input(t))
	require.NoError(t, err)
	require.Len(t, res.Violations, 1)
	require.Empty(t, res.Synonyms)
}

func TestRunKeepsCloseSynonym(t *testing.T) {
	d := fixture(t)
	d.Skills[2].Items[0] = "RESTful APIs"
	f := &ai.Fake{
		Analysis: ats.JobAnalysis{Required: []string{"RESTful APIs"}},
		Drafts:   []ai.TailorDraft{{Resume: d, Synonyms: []profile.Synonym{{JobTerm: "RESTful APIs", ProfileSkill: "REST APIs"}}}},
	}
	res, err := newService(f).Run(context.Background(), input(t))
	require.NoError(t, err)
	require.Empty(t, res.Violations)
	require.Len(t, res.Synonyms, 1)
}

func TestCloseSynonyms(t *testing.T) {
	keep := [][2]string{{"RESTful APIs", "REST APIs"}, {"PostgreSQL", "Postgres"}, {"Vue.js", "Vue"}, {"MongoDB", "Mongo"}}
	// Same word after normalizing: nothing to tell the user, matching already treats them alike.
	drop := [][2]string{{"CSS", "CSS"}, {"NodeJS", "Node.js"}, {"Docker", "R"}, {"MongoDB", "Go"}, {"JavaScript", "Java"}, {"MySQL", "SQL"}, {"React Native", "React"}, {"Kubernetes", "Git"}}
	for _, p := range keep {
		require.Len(t, closeSynonyms([]profile.Synonym{{JobTerm: p[0], ProfileSkill: p[1]}}), 1, p)
	}
	for _, p := range drop {
		require.Empty(t, closeSynonyms([]profile.Synonym{{JobTerm: p[0], ProfileSkill: p[1]}}), p)
	}
}

func TestRunRejectsEmptyDraft(t *testing.T) {
	f := &ai.Fake{Drafts: []ai.TailorDraft{{}}}
	_, err := newService(f).Run(context.Background(), input(t))
	require.ErrorIs(t, err, ai.ErrBadResponse)
}
