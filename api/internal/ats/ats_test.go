package ats

import (
	"testing"

	"github.com/stretchr/testify/require"

	"jobbi/api/internal/profile"
)

func TestNormalize(t *testing.T) {
	for _, s := range []string{"Node.js", "NodeJS", "node js", "Node-JS"} {
		require.Equal(t, "nodejs", Normalize(s), s)
	}
	require.Equal(t, "cicd", Normalize("CI/CD"))
	require.Equal(t, "c#", Normalize("C#"))
}

var vml = JobAnalysis{
	Required:   []string{"HTML", "CSS", "Git", "PostgreSQL", "NodeJS", "C#", "PHP"},
	NiceToHave: []string{"React", "CI/CD"},
}

func TestCoverage(t *testing.T) {
	text := "SKILLS Languages: JavaScript, HTML5, CSS\nAPIs & Data: Node.js, PostgreSQL, Git and GitHub\nFrontend: React, Tailwind CSS"
	got := Coverage(vml, text)
	require.ElementsMatch(t, []string{"HTML", "CSS", "Git", "PostgreSQL", "NodeJS", "React"}, got.Matched)
	require.ElementsMatch(t, []string{"C#", "PHP", "CI/CD"}, got.Missing)
	require.Equal(t, 9, got.Total)
}

func TestCoverageWholeWord(t *testing.T) {
	got := Coverage(JobAnalysis{Required: []string{"Go"}}, "Built dashboards with Google Analytics")
	require.Equal(t, []string{"Go"}, got.Missing)
	got = Coverage(JobAnalysis{Required: []string{"Go"}}, "Services in Go, Docker")
	require.Equal(t, []string{"Go"}, got.Matched)
}

func TestCoverageMultiWord(t *testing.T) {
	got := Coverage(JobAnalysis{Required: []string{"Tailwind CSS", "REST APIs"}}, "React, Tailwind CSS, RESTful APIs")
	require.Equal(t, []string{"Tailwind CSS"}, got.Matched)
	require.Equal(t, []string{"REST APIs"}, got.Missing)
}

func TestVocabulary(t *testing.T) {
	p := profile.Profile{Skills: []profile.SkillGroup{{Items: []string{"React"}}}}
	v := Vocabulary(p, vml, CommonTerms())
	require.Contains(t, v, "React")
	require.Contains(t, v, "C#")
	require.Contains(t, v, "Kubernetes")
	require.Greater(t, len(CommonTerms()), 100)
}

func TestMentions(t *testing.T) {
	require.True(t, Mentions("Built APIs with Node.js and Express", "NodeJS"))
	require.False(t, Mentions("Built go to market pages", "Go"))
	require.True(t, Mentions("Services in Go and Python", "Go"))
	require.False(t, Mentions("RESTful APIs", "REST"))
}

func TestMentionsSlashAndHyphen(t *testing.T) {
	require.True(t, Mentions("Built with React/TypeScript", "TypeScript"))
	require.True(t, Mentions("AWS-hosted apps", "AWS"))
	require.True(t, Mentions("Objective-C and CI/CD", "Objective-C"))
	require.True(t, Mentions("Objective-C and CI/CD", "CI/CD"))
	got := Coverage(JobAnalysis{Required: []string{"CSS"}}, "Skills: HTML/CSS")
	require.Equal(t, []string{"CSS"}, got.Matched)
}
