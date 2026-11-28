package httpapi

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"

	"jobbi/api/internal/ai"
	"jobbi/api/internal/profile"
)

func docxBytes(t *testing.T, text string) []byte {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, _ := zw.Create("word/document.xml")
	_, _ = w.Write([]byte(`<w:document xmlns:w="w"><w:body><w:p><w:r><w:t>` + text + `</w:t></w:r></w:p></w:body></w:document>`))
	require.NoError(t, zw.Close())
	return buf.Bytes()
}

func (s *testServer) upload(path, filename string, content []byte, key string) *httptest.ResponseRecorder {
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	fw, _ := mw.CreateFormFile("resume", filename)
	_, _ = fw.Write(content)
	_ = mw.Close()
	req := httptest.NewRequest(http.MethodPost, path, &body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	if key != "" {
		req.Header.Set("X-AI-Key", key)
	}
	if s.cookie != nil {
		req.AddCookie(s.cookie)
	}
	w := httptest.NewRecorder()
	s.r.ServeHTTP(w, req)
	return w
}

func checkupFake(t *testing.T) *ai.Fake {
	return &ai.Fake{
		Extracted:        fixtureProfile(t),
		CheckupQuestions: []ai.Question{{ID: "q1", Topic: "Length", Text: "One page or two?", Options: []ai.Option{{Label: "One page", Hint: "Jobbi trims to fit"}}}},
	}
}

func TestCheckupParseDocx(t *testing.T) {
	s := tailoringServer(t, checkupFake(t))
	s.login("a@example.com")
	w := s.upload("/api/checkup/parse", "resume.docx", docxBytes(t, "Mai Chanthara, Frontend Developer"), "test-key")
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	var got struct {
		Profile   profile.Profile `json:"profile"`
		Questions []ai.Question   `json:"questions"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &got))
	require.Equal(t, "Mai Chanthara", got.Profile.Contact.FullName)
	require.Len(t, got.Questions, 1)
}

func TestCheckupParseRejects(t *testing.T) {
	s := tailoringServer(t, checkupFake(t))
	s.login("a@example.com")
	require.Equal(t, "ai_key_missing", errCode(t, s.upload("/api/checkup/parse", "r.docx", docxBytes(t, "x"), "")))
	require.Equal(t, "unsupported_file", errCode(t, s.upload("/api/checkup/parse", "r.txt", []byte("hello"), "k")))
	require.Equal(t, "unreadable_resume", errCode(t, s.upload("/api/checkup/parse", "r.docx", docxBytes(t, ""), "k")))
	require.Equal(t, "file_too_large", errCode(t, s.upload("/api/checkup/parse", "r.docx", bytes.Repeat([]byte("a"), 5<<20+1), "k")))
}

func TestCheckupFinish(t *testing.T) {
	f := checkupFake(t)
	applied := fixtureProfile(t)
	applied.Experience[1].Title = "Founder & Web Developer"
	f.Applied = ai.CheckupResult{Profile: applied, Rules: profile.HonestyRules{BannedPhrases: []string{"technical lead"}, PageLimit: 1}}
	s := tailoringServer(t, f)
	s.login("a@example.com")
	body := map[string]any{"profile": fixtureProfile(t), "answers": []ai.Answer{{Question: "Did you lead?", Chosen: []string{"No"}}}}
	w := s.do(http.MethodPost, "/api/checkup/finish", body, withKey)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	var got ai.CheckupResult
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &got))
	require.Equal(t, []string{"technical lead"}, got.Rules.BannedPhrases)
	require.Equal(t, "Founder & Web Developer", got.Profile.Experience[1].Title)
}

func TestCheckupFinishRejectsBrokenProfile(t *testing.T) {
	f := checkupFake(t)
	f.Applied = ai.CheckupResult{Profile: profile.Profile{Contact: profile.Contact{FullName: "X"}}}
	s := tailoringServer(t, f)
	s.login("a@example.com")
	w := s.do(http.MethodPost, "/api/checkup/finish", map[string]any{"profile": fixtureProfile(t), "answers": []ai.Answer{}}, withKey)
	require.Equal(t, http.StatusBadGateway, w.Code)
	require.Equal(t, "ai_bad_response", errCode(t, w))
}
