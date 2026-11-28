package pdf

import (
	"context"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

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

func render(t *testing.T, p profile.Profile) []byte {
	t.Helper()
	url := os.Getenv("JOBBI_CHROME_URL")
	require.NotEmpty(t, url, "run via make test-api")
	b, err := NewChromeRenderer(url).Render(context.Background(), p)
	require.NoError(t, err)
	require.True(t, strings.HasPrefix(string(b), "%PDF"))
	return b
}

func before(t *testing.T, text, a, b string) {
	t.Helper()
	ia, ib := strings.Index(text, a), strings.Index(text, b)
	require.True(t, ia >= 0, "missing %q", a)
	require.True(t, ib >= 0, "missing %q", b)
	require.Less(t, ia, ib, "%q should come before %q", a, b)
}

func TestRenderReadsInOrder(t *testing.T) {
	p := fixture(t)
	text, err := Text(render(t, p))
	require.NoError(t, err)
	before(t, text, "MAI CHANTHARA", "SUMMARY")
	before(t, text, "SUMMARY", "EXPERIENCE")
	before(t, text, "Frontend Developer, Lotus Leaf Studio", "Built React features")
	before(t, text, "Founder & Web Developer, Riverside Noodle Bar", "Built an end-to-end online ordering")
}

func TestHyphenNotMerged(t *testing.T) {
	text, err := Text(render(t, fixture(t)))
	require.NoError(t, err)
	require.Contains(t, text, "end-to-end")
	require.Contains(t, text, "mai-chanthara.example")
}

func TestFixtureIsOnePage(t *testing.T) {
	n, err := Pages(render(t, fixture(t)))
	require.NoError(t, err)
	require.Equal(t, 1, n)
}

func TestFileName(t *testing.T) {
	require.Equal(t, "Mai Chanthara - Resume.pdf", FileName(fixture(t)))
}
