package store

import (
	"context"
	"encoding/json"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"jobbi/api/internal/profile"
)

// newTestStore gives each test an empty, migrated database.
func newTestStore(t *testing.T) *Store {
	t.Helper()
	dsn := testDSN(t)
	require.NoError(t, Migrate(dsn))
	require.NoError(t, MigrateDown(dsn))
	require.NoError(t, Migrate(dsn))
	s, err := Open(dsn)
	require.NoError(t, err)
	t.Cleanup(func() { s.Close() })
	return s
}

func fixture(t *testing.T) profile.Profile {
	t.Helper()
	b, err := os.ReadFile("../../testdata/profile_example.json")
	require.NoError(t, err)
	var p profile.Profile
	require.NoError(t, json.Unmarshal(b, &p))
	return p
}

func TestProfileVersions(t *testing.T) {
	s, ctx := newTestStore(t), context.Background()
	uid, err := s.CreateUser(ctx, "a@example.com", "hash")
	require.NoError(t, err)
	p := fixture(t)
	v1, err := s.SaveProfile(ctx, uid, p)
	require.NoError(t, err)
	p.Headline = "Web Developer"
	v2, err := s.SaveProfile(ctx, uid, p)
	require.NoError(t, err)
	require.Equal(t, 1, v1)
	require.Equal(t, 2, v2)
	v, got, err := s.LatestProfile(ctx, uid)
	require.NoError(t, err)
	require.Equal(t, 2, v)
	require.Equal(t, p, got)
}

func TestUserIsolation(t *testing.T) {
	s, ctx := newTestStore(t), context.Background()
	a, _ := s.CreateUser(ctx, "a@example.com", "h")
	b, _ := s.CreateUser(ctx, "b@example.com", "h")
	_, err := s.SaveProfile(ctx, a, fixture(t))
	require.NoError(t, err)
	tid, err := s.SaveTailoring(ctx, a, Job{Company: "VML", Title: "Dev", Description: "jd", Analysis: json.RawMessage(`{}`)}, Tailoring{ProfileVersion: 1, Intensity: "balanced", Resume: fixture(t),
		Fit: json.RawMessage(`{"level":"good"}`), Coverage: json.RawMessage(`{}`), Violations: json.RawMessage(`[]`), PDF: []byte("%PDF"), Pages: 1})
	require.NoError(t, err)

	_, err = s.GetTailoring(ctx, b, tid)
	require.ErrorIs(t, err, ErrNotFound)
	list, err := s.ListTailorings(ctx, b)
	require.NoError(t, err)
	require.Empty(t, list)
	_, _, err = s.LatestProfile(ctx, b)
	require.ErrorIs(t, err, ErrNotFound)

	mine, err := s.ListTailorings(ctx, a)
	require.NoError(t, err)
	require.Len(t, mine, 1)
	require.Equal(t, "VML", mine[0].Company)
	got, err := s.GetTailoring(ctx, a, tid)
	require.NoError(t, err)
	require.Equal(t, []byte("%PDF"), got.PDF)
}

func TestSessionExpiry(t *testing.T) {
	s, ctx := newTestStore(t), context.Background()
	uid, _ := s.CreateUser(ctx, "a@example.com", "h")
	now := time.Now().UTC()
	require.NoError(t, s.CreateSession(ctx, uid, "abc", now.Add(time.Hour)))
	got, err := s.SessionUser(ctx, "abc", now)
	require.NoError(t, err)
	require.Equal(t, uid, got)
	_, err = s.SessionUser(ctx, "abc", now.Add(2*time.Hour))
	require.ErrorIs(t, err, ErrNotFound)
}

func TestRulesDefaultEmpty(t *testing.T) {
	s, ctx := newTestStore(t), context.Background()
	uid, _ := s.CreateUser(ctx, "a@example.com", "h")
	r, err := s.Rules(ctx, uid)
	require.NoError(t, err)
	require.Empty(t, r.BannedPhrases)
	r.BannedPhrases = []string{"full-stack"}
	require.NoError(t, s.SaveRules(ctx, uid, r))
	r2, err := s.Rules(ctx, uid)
	require.NoError(t, err)
	require.Equal(t, []string{"full-stack"}, r2.BannedPhrases)
}

func TestSaveTailoringIsAtomic(t *testing.T) {
	s, ctx := newTestStore(t), context.Background()
	a, _ := s.CreateUser(ctx, "a@example.com", "h")
	_, err := s.SaveTailoring(ctx, a, Job{Company: "VML", Title: "Dev", Description: "jd", Analysis: json.RawMessage(`{}`)},
		Tailoring{Intensity: "not-a-level", Resume: fixture(t), Fit: json.RawMessage(`{}`), Coverage: json.RawMessage(`{}`), Violations: json.RawMessage(`[]`), PDF: []byte("x")})
	require.Error(t, err)
	var jobs int
	require.NoError(t, s.db.QueryRow(`SELECT COUNT(*) FROM jobs`).Scan(&jobs))
	require.Equal(t, 0, jobs, "a failed tailoring must not leave its job row behind")
}

func TestDeleteExpiredSessions(t *testing.T) {
	s, ctx := newTestStore(t), context.Background()
	uid, _ := s.CreateUser(ctx, "a@example.com", "h")
	now := time.Now().UTC()
	require.NoError(t, s.CreateSession(ctx, uid, "old", now.Add(-time.Hour)))
	require.NoError(t, s.CreateSession(ctx, uid, "new", now.Add(time.Hour)))
	require.NoError(t, s.DeleteExpiredSessions(ctx, now))
	var n int
	require.NoError(t, s.db.QueryRow(`SELECT COUNT(*) FROM sessions`).Scan(&n))
	require.Equal(t, 1, n)
}

func TestProfileAtAndUpdateTailoring(t *testing.T) {
	s, ctx := newTestStore(t), context.Background()
	a, _ := s.CreateUser(ctx, "a@example.com", "h")
	b, _ := s.CreateUser(ctx, "b@example.com", "h")
	p := fixture(t)
	_, _ = s.SaveProfile(ctx, a, p)
	p2 := fixture(t)
	p2.Headline = "Changed"
	_, _ = s.SaveProfile(ctx, a, p2)
	got, err := s.ProfileAt(ctx, a, 1)
	require.NoError(t, err)
	require.Equal(t, p.Headline, got.Headline)
	_, err = s.ProfileAt(ctx, b, 1)
	require.ErrorIs(t, err, ErrNotFound)

	id, err := s.SaveTailoring(ctx, a, Job{Company: "VML", Title: "Dev", Description: "jd", Analysis: json.RawMessage(`{}`)},
		Tailoring{ProfileVersion: 1, Intensity: "balanced", Resume: p, Fit: json.RawMessage(`{}`), Coverage: json.RawMessage(`{}`), Violations: json.RawMessage(`[{"reason":"x"}]`), PDF: []byte("old"), Pages: 2})
	require.NoError(t, err)
	edited := p
	edited.Summary = "Edited summary."
	upd := Tailoring{Resume: edited, Coverage: json.RawMessage(`{"total":1}`), Violations: json.RawMessage(`[]`), PDF: []byte("new"), Pages: 1}
	require.ErrorIs(t, s.UpdateTailoring(ctx, b, id, upd), ErrNotFound)
	require.NoError(t, s.UpdateTailoring(ctx, a, id, upd))
	tl, err := s.GetTailoring(ctx, a, id)
	require.NoError(t, err)
	require.Equal(t, "Edited summary.", tl.Resume.Summary)
	require.Equal(t, []byte("new"), tl.PDF)
	require.Equal(t, 1, tl.Pages)
	require.JSONEq(t, `[]`, string(tl.Violations))
}
