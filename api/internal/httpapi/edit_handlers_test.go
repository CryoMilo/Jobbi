package httpapi

import (
	"encoding/json"
	"net/http"
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"

	"jobbi/api/internal/ai"
	"jobbi/api/internal/profile"
)

type editResp struct {
	ID         int64             `json:"id"`
	Resume     profile.Profile   `json:"resume"`
	Violations []json.RawMessage `json:"violations"`
	Changes    []string          `json:"changes"`
	Fit        ai.FitVerdict     `json:"fit"`
}

// createFlagged makes a tailoring whose draft has an invented skill, so it starts blocked.
func createFlagged(t *testing.T, s *testServer, f *ai.Fake) string {
	bad := fixtureProfile(t)
	bad.Summary += " Kubernetes expert."
	f.Drafts = []ai.TailorDraft{{Resume: bad}}
	s.login("a@example.com")
	s.do(http.MethodPut, "/api/profile", fixtureProfile(t), nil)
	w := s.do(http.MethodPost, "/api/tailorings", vmlJob, withKey)
	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())
	var r editResp
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &r))
	require.Len(t, r.Violations, 1)
	return strconv.FormatInt(r.ID, 10)
}

func TestEditResumeClearsViolations(t *testing.T) {
	f := goodFake(t)
	s := tailoringServer(t, f)
	id := createFlagged(t, s, f)
	require.Equal(t, http.StatusConflict, s.do(http.MethodGet, "/api/tailorings/"+id+"/pdf", nil, nil).Code)

	edited := fixtureProfile(t)
	edited.Summary = "Frontend developer who ships React apps."
	w := s.do(http.MethodPut, "/api/tailorings/"+id+"/resume", edited, nil)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	var r editResp
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &r))
	require.Empty(t, r.Violations)
	require.Equal(t, "Frontend developer who ships React apps.", r.Resume.Summary)
	require.Equal(t, "good", r.Fit.Level)
	require.Equal(t, http.StatusOK, s.do(http.MethodGet, "/api/tailorings/"+id+"/pdf", nil, nil).Code)
}

func TestEditResumeStillChecked(t *testing.T) {
	f := goodFake(t)
	s := tailoringServer(t, f)
	id := createFlagged(t, s, f)
	edited := fixtureProfile(t)
	edited.Experience[0].Title = "Technical Lead"
	w := s.do(http.MethodPut, "/api/tailorings/"+id+"/resume", edited, nil)
	require.Equal(t, http.StatusOK, w.Code)
	var r editResp
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &r))
	require.Len(t, r.Violations, 1)
}

func TestEditResumeInvalid(t *testing.T) {
	f := goodFake(t)
	s := tailoringServer(t, f)
	id := createFlagged(t, s, f)
	empty := fixtureProfile(t)
	empty.Experience, empty.Projects = nil, nil
	w := s.do(http.MethodPut, "/api/tailorings/"+id+"/resume", empty, nil)
	require.Equal(t, http.StatusBadRequest, w.Code)
	require.Equal(t, "invalid_resume", errCode(t, w))
}

func TestEditOtherUser404(t *testing.T) {
	f := goodFake(t)
	s := tailoringServer(t, f)
	id := createFlagged(t, s, f)
	s.cookie = nil
	s.login("b@example.com")
	require.Equal(t, http.StatusNotFound, s.do(http.MethodPut, "/api/tailorings/"+id+"/resume", fixtureProfile(t), nil).Code)
	require.Equal(t, http.StatusNotFound, s.do(http.MethodPost, "/api/tailorings/"+id+"/proofread", nil, withKey).Code)
}

func TestProofreadEndpoint(t *testing.T) {
	f := goodFake(t)
	s := tailoringServer(t, f)
	id := createFlagged(t, s, f)
	require.Equal(t, "ai_key_missing", errCode(t, s.do(http.MethodPost, "/api/tailorings/"+id+"/proofread", nil, nil)))

	fixed := fixtureProfile(t)
	fixed.Summary = "Frontend developer, fixed."
	f.ProofreadResult = ai.ProofreadResult{Resume: fixed, Changes: []string{`"devloper" → "developer"`}}
	w := s.do(http.MethodPost, "/api/tailorings/"+id+"/proofread", nil, withKey)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	var r editResp
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &r))
	require.Equal(t, []string{`"devloper" → "developer"`}, r.Changes)
	require.Equal(t, "Frontend developer, fixed.", r.Resume.Summary)
	require.Empty(t, r.Violations)
}
