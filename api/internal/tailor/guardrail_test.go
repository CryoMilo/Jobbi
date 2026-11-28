package tailor

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	"jobbi/api/internal/ats"
	"jobbi/api/internal/profile"
)

func fixture(t *testing.T) profile.Profile {
	t.Helper()
	b, err := os.ReadFile("../../testdata/profile_example.json")
	require.NoError(t, err)
	var p profile.Profile
	require.NoError(t, json.Unmarshal(b, &p))
	return p
}

func vocab(p profile.Profile) []string {
	return ats.Vocabulary(p, ats.JobAnalysis{Required: []string{"RESTful APIs", "Kubernetes"}}, ats.CommonTerms())
}

func TestCheckCleanDraftPasses(t *testing.T) {
	src := fixture(t)
	require.Empty(t, Check(src, src, profile.HonestyRules{}, vocab(src)))
}

func TestCheckFlagsNewSkill(t *testing.T) {
	src := fixture(t)
	d := fixture(t)
	d.Summary += " Experienced with Kubernetes."
	v := Check(d, src, profile.HonestyRules{}, vocab(src))
	require.Len(t, v, 1)
	require.Equal(t, "summary", v[0].Section)
	require.Contains(t, v[0].Reason, "Kubernetes")
}

func TestCheckAllowsSynonym(t *testing.T) {
	src := fixture(t)
	d := fixture(t)
	d.Skills[2].Items[0] = "RESTful APIs"
	rules := profile.HonestyRules{Synonyms: []profile.Synonym{{JobTerm: "RESTful APIs", ProfileSkill: "REST APIs"}}}
	require.Empty(t, Check(d, src, rules, vocab(src)))
	require.NotEmpty(t, Check(d, src, profile.HonestyRules{}, vocab(src)))
}

func TestCheckFlagsNewNumber(t *testing.T) {
	src := fixture(t)
	d := fixture(t)
	d.Experience[1].Bullets[0] = "Built an end-to-end online ordering web app handling 300+ orders a day"
	v := Check(d, src, profile.HonestyRules{}, vocab(src))
	require.Len(t, v, 1)
	require.Contains(t, v[0].Reason, "300")
}

func TestCheckBannedPhrase(t *testing.T) {
	src := fixture(t)
	d := fixture(t)
	d.Headline = "Full-Stack Developer"
	v := Check(d, src, profile.HonestyRules{BannedPhrases: []string{"full stack"}}, vocab(src))
	require.Len(t, v, 1)
	require.Equal(t, "headline", v[0].Section)
}

func TestCheckTitleChanged(t *testing.T) {
	src := fixture(t)
	d := fixture(t)
	d.Experience[1].Title = "Technical Lead"
	v := Check(d, src, profile.HonestyRules{}, vocab(src))
	require.Len(t, v, 1)
	require.Equal(t, "experience[1]", v[0].Section)
}

func TestCheckFamiliarOnlyInSkills(t *testing.T) {
	src := fixture(t)
	rules := profile.HonestyRules{SkillConfidence: map[string]profile.Confidence{"Node.js": profile.Familiar}}
	require.Empty(t, Check(src, src, rules, vocab(src)))
	d := fixture(t)
	d.Experience[0].Bullets[0] = "Built React and Node.js features for 4 client websites"
	v := Check(d, src, rules, vocab(src))
	require.Len(t, v, 1)
	require.Contains(t, v[0].Reason, "Node.js")
}

func TestCheckDegreeChanged(t *testing.T) {
	src := fixture(t)
	d := fixture(t)
	d.Education[0].Degree = "M.Sc. Information Technology"
	v := Check(d, src, profile.HonestyRules{}, vocab(src))
	require.Len(t, v, 1)
	require.Equal(t, "education[0]", v[0].Section)
}

func TestCheckProjectRenamed(t *testing.T) {
	src := fixture(t)
	d := fixture(t)
	d.Projects[0].Name = "Enterprise Ordering Platform"
	v := Check(d, src, profile.HonestyRules{}, vocab(src))
	require.Len(t, v, 1)
	require.Equal(t, "projects[0]", v[0].Section)
}

func TestCheckSkillGroupName(t *testing.T) {
	src := fixture(t)
	d := fixture(t)
	d.Skills[0].Name = "Kubernetes & AWS"
	require.NotEmpty(t, Check(d, src, profile.HonestyRules{}, vocab(src)))
}

func TestCheckLocationChanged(t *testing.T) {
	src := fixture(t)
	d := fixture(t)
	d.Experience[0].Location = "Singapore"
	require.Len(t, Check(d, src, profile.HonestyRules{}, vocab(src)), 1)
}

func TestCheckTwoRolesSameCompany(t *testing.T) {
	src := fixture(t)
	promo := src.Experience[0]
	promo.Title, promo.Start, promo.End = "Senior Frontend Developer", "Jan 2025", "Present"
	src.Experience[0].End = "Dec 2024"
	src.Experience = append([]profile.Experience{promo}, src.Experience...)
	require.Empty(t, Check(src, src, profile.HonestyRules{}, vocab(src)))
}

func TestCheckBannedPhraseVariant(t *testing.T) {
	src := fixture(t)
	d := fixture(t)
	d.Headline = "Fullstack Developer"
	require.Len(t, Check(d, src, profile.HonestyRules{BannedPhrases: []string{"full-stack"}}, vocab(src)), 1)
}

func TestCheckSlashHidesSkill(t *testing.T) {
	src := fixture(t)
	d := fixture(t)
	d.Experience[0].Bullets[0] = "Built React/Kubernetes features for 4 client websites"
	require.NotEmpty(t, Check(d, src, profile.HonestyRules{}, vocab(src)))
}
