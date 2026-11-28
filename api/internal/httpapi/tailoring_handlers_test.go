package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"jobbi/api/internal/ai"
	"jobbi/api/internal/ats"
	"jobbi/api/internal/profile"
	"jobbi/api/internal/tailor"
)

type fakePDF struct{}

func (fakePDF) Render(_ context.Context, r profile.Profile) ([]byte, error) {
	return []byte("%PDF-1.4 " + r.Summary + " " + strings.Join(r.AllSkills(), ", ")), nil
}

func tailoringServer(t *testing.T, f *ai.Fake) *testServer {
	return newTestServer(t, func(d *Deps) {
		d.Tailor = tailor.Service{AI: f, PDF: fakePDF{},
			Text:  func(b []byte) (string, error) { return string(b), nil },
			Pages: func([]byte) (int, error) { return 1, nil }}
	})
}

func goodFake(t *testing.T) *ai.Fake {
	d := fixtureProfile(t)
	d.Skills[2].Items[0] = "RESTful APIs"
	return &ai.Fake{
		Analysis: ats.JobAnalysis{Required: []string{"React", "RESTful APIs", "C#"}},
		Verdict:  ai.FitVerdict{Level: "good", Reason: "Weakest: C#", RequiredMet: 2, RequiredTotal: 3},
		Drafts:   []ai.TailorDraft{{Resume: d, Synonyms: []profile.Synonym{{JobTerm: "RESTful APIs", ProfileSkill: "REST APIs"}}}},
	}
}

var vmlJob = map[string]string{"company": "VML", "title": "Digital Platform Developer", "jobDescription": "React, RESTful APIs, C#", "intensity": "balanced"}
var withKey = map[string]string{"X-AI-Key": "test-key"}

func TestCreateTailoring(t *testing.T) {
	s := tailoringServer(t, goodFake(t))
	s.login("a@example.com")
	s.do(http.MethodPut, "/api/profile", fixtureProfile(t), nil)
	w := s.do(http.MethodPost, "/api/tailorings", vmlJob, withKey)
	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())
	var got struct {
		ID       int64              `json:"id"`
		Fit      ai.FitVerdict      `json:"fit"`
		Coverage ats.CoverageResult `json:"coverage"`
		Synonyms []profile.Synonym  `json:"synonyms"`
		Pages    int                `json:"pages"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &got))
	require.Equal(t, "good", got.Fit.Level)
	require.Equal(t, []string{"React", "RESTful APIs"}, got.Coverage.Matched)
	require.Len(t, got.Synonyms, 1)

	w = s.do(http.MethodGet, "/api/tailorings", nil, nil)
	require.Equal(t, http.StatusOK, w.Code)
	var list []map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &list))
	require.Len(t, list, 1)
	require.Equal(t, "good", list[0]["fitLevel"])
	require.EqualValues(t, 2, list[0]["matched"])
	require.EqualValues(t, 3, list[0]["total"])
	require.Equal(t, "VML", list[0]["company"])

	w = s.do(http.MethodGet, "/api/tailorings/"+strconv.FormatInt(got.ID, 10), nil, nil)
	require.Equal(t, http.StatusOK, w.Code)
	require.Contains(t, w.Body.String(), `"synonyms"`)
	require.NotContains(t, w.Body.String(), `"pdf"`)
}

func TestCreateNoKey(t *testing.T) {
	s := tailoringServer(t, goodFake(t))
	s.login("a@example.com")
	s.do(http.MethodPut, "/api/profile", fixtureProfile(t), nil)
	w := s.do(http.MethodPost, "/api/tailorings", vmlJob, nil)
	require.Equal(t, http.StatusBadRequest, w.Code)
	require.Equal(t, "ai_key_missing", errCode(t, w))
}

func TestCreateNoProfile(t *testing.T) {
	s := tailoringServer(t, goodFake(t))
	s.login("a@example.com")
	w := s.do(http.MethodPost, "/api/tailorings", vmlJob, withKey)
	require.Equal(t, http.StatusConflict, w.Code)
	require.Equal(t, "no_profile", errCode(t, w))
}

func TestCreateBadKey(t *testing.T) {
	s := tailoringServer(t, &ai.Fake{Err: ai.ErrInvalidKey})
	s.login("a@example.com")
	s.do(http.MethodPut, "/api/profile", fixtureProfile(t), nil)
	w := s.do(http.MethodPost, "/api/tailorings", vmlJob, withKey)
	require.Equal(t, http.StatusBadRequest, w.Code)
	require.Equal(t, "ai_key_invalid", errCode(t, w))
	w = s.do(http.MethodGet, "/api/tailorings", nil, nil)
	require.JSONEq(t, `[]`, w.Body.String())
}

func TestCreateErrorMapping(t *testing.T) {
	for _, tc := range []struct {
		err    error
		status int
		code   string
	}{{ai.ErrQuota, 429, "ai_quota"}, {ai.ErrBadResponse, 502, "ai_bad_response"}, {ai.ErrBusy, 503, "ai_busy"}} {
		s := tailoringServer(t, &ai.Fake{Err: tc.err})
		s.login("a@example.com")
		s.do(http.MethodPut, "/api/profile", fixtureProfile(t), nil)
		w := s.do(http.MethodPost, "/api/tailorings", vmlJob, withKey)
		require.Equal(t, tc.status, w.Code)
		require.Equal(t, tc.code, errCode(t, w))
	}
}

func TestCreateJobTooLong(t *testing.T) {
	s := tailoringServer(t, goodFake(t))
	s.login("a@example.com")
	s.do(http.MethodPut, "/api/profile", fixtureProfile(t), nil)
	job := map[string]string{"company": "X", "title": "Y", "jobDescription": strings.Repeat("a", 20001), "intensity": "balanced"}
	w := s.do(http.MethodPost, "/api/tailorings", job, withKey)
	require.Equal(t, http.StatusBadRequest, w.Code)
	require.Equal(t, "job_too_long", errCode(t, w))
}

func TestPdfFilenameAndBlock(t *testing.T) {
	f := goodFake(t)
	s := tailoringServer(t, f)
	s.login("a@example.com")
	s.do(http.MethodPut, "/api/profile", fixtureProfile(t), nil)
	w := s.do(http.MethodPost, "/api/tailorings", vmlJob, withKey)
	var got struct{ ID int64 }
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &got))
	w = s.do(http.MethodGet, "/api/tailorings/"+strconv.FormatInt(got.ID, 10)+"/pdf", nil, nil)
	require.Equal(t, http.StatusOK, w.Code)
	require.Equal(t, "application/pdf", w.Header().Get("Content-Type"))
	require.Equal(t, `attachment; filename="Mai Chanthara - Resume.pdf"`, w.Header().Get("Content-Disposition"))

	bad := fixtureProfile(t)
	bad.Summary += " Kubernetes expert."
	f.Drafts = []ai.TailorDraft{{Resume: bad}}
	f.TailorCalls = 0
	w = s.do(http.MethodPost, "/api/tailorings", vmlJob, withKey)
	require.Equal(t, http.StatusCreated, w.Code)
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &got))
	w = s.do(http.MethodGet, "/api/tailorings/"+strconv.FormatInt(got.ID, 10)+"/pdf", nil, nil)
	require.Equal(t, http.StatusConflict, w.Code)
	require.Equal(t, "has_violations", errCode(t, w))

	w = s.do(http.MethodGet, "/api/tailorings", nil, nil)
	var list []map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &list))
	require.Len(t, list, 2)
	require.Equal(t, true, list[0]["blocked"])
	require.Equal(t, false, list[1]["blocked"])
}

func TestOtherUserTailoring404(t *testing.T) {
	s := tailoringServer(t, goodFake(t))
	s.login("a@example.com")
	s.do(http.MethodPut, "/api/profile", fixtureProfile(t), nil)
	w := s.do(http.MethodPost, "/api/tailorings", vmlJob, withKey)
	var got struct{ ID int64 }
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &got))
	s.cookie = nil
	s.login("b@example.com")
	id := strconv.FormatInt(got.ID, 10)
	require.Equal(t, http.StatusNotFound, s.do(http.MethodGet, "/api/tailorings/"+id, nil, nil).Code)
	require.Equal(t, http.StatusNotFound, s.do(http.MethodGet, "/api/tailorings/"+id+"/pdf", nil, nil).Code)
}
