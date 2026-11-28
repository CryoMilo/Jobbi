package profile

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

func loadFixture(t *testing.T) Profile {
	t.Helper()
	b, err := os.ReadFile("../../testdata/profile_example.json")
	require.NoError(t, err)
	var p Profile
	require.NoError(t, json.Unmarshal(b, &p))
	return p
}

func TestFixtureRoundTrip(t *testing.T) {
	p := loadFixture(t)
	require.Equal(t, "Mai Chanthara", p.Contact.FullName)
	b, err := json.Marshal(p)
	require.NoError(t, err)
	var q Profile
	require.NoError(t, json.Unmarshal(b, &q))
	require.Equal(t, p, q)
}

func TestValidate(t *testing.T) {
	p := loadFixture(t)
	require.NoError(t, p.Validate())
	p.Contact.FullName = ""
	require.Error(t, p.Validate())

	q := loadFixture(t)
	q.Experience, q.Projects = nil, nil
	require.Error(t, q.Validate())

	r := loadFixture(t)
	r.Experience[0].Start = ""
	require.Error(t, r.Validate())
}

func TestAllSkills(t *testing.T) {
	p := loadFixture(t)
	s := p.AllSkills()
	require.Contains(t, s, "React")
	require.Contains(t, s, "Node.js")
	require.Len(t, s, 19)
}
