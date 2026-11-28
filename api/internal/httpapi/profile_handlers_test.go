package httpapi

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"jobbi/api/internal/profile"
)

func TestPutGetProfile(t *testing.T) {
	s := newTestServer(t, nil)
	s.login("a@example.com")
	w := s.do(http.MethodGet, "/api/profile", nil, nil)
	require.Equal(t, http.StatusNotFound, w.Code)
	require.Equal(t, "no_profile", errCode(t, w))

	p := fixtureProfile(t)
	w = s.do(http.MethodPut, "/api/profile", p, nil)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	require.JSONEq(t, `{"version":1}`, w.Body.String())

	w = s.do(http.MethodGet, "/api/profile", nil, nil)
	require.Equal(t, http.StatusOK, w.Code)
	var got struct {
		Version int             `json:"version"`
		Profile profile.Profile `json:"profile"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &got))
	require.Equal(t, 1, got.Version)
	require.Equal(t, p, got.Profile)
}

func TestPutInvalidProfile(t *testing.T) {
	s := newTestServer(t, nil)
	s.login("a@example.com")
	p := fixtureProfile(t)
	p.Contact.FullName = ""
	w := s.do(http.MethodPut, "/api/profile", p, nil)
	require.Equal(t, http.StatusBadRequest, w.Code)
	require.Equal(t, "invalid_profile", errCode(t, w))
	require.Contains(t, w.Body.String(), "fullName")
}

func TestRulesRoundTrip(t *testing.T) {
	s := newTestServer(t, nil)
	s.login("a@example.com")
	r := profile.HonestyRules{BannedPhrases: []string{"full-stack"}, PageLimit: 1}
	w := s.do(http.MethodPut, "/api/honesty-rules", r, nil)
	require.Equal(t, http.StatusNoContent, w.Code)
	w = s.do(http.MethodGet, "/api/honesty-rules", nil, nil)
	require.Equal(t, http.StatusOK, w.Code)
	var got profile.HonestyRules
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &got))
	require.Equal(t, r.BannedPhrases, got.BannedPhrases)
}
