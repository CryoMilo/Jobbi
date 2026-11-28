package ai

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"jobbi/api/internal/ats"
	"jobbi/api/internal/profile"
)

const key = "sk-test-SECRET123"

// geminiReply wraps text the way Gemini's generateContent returns it.
func geminiReply(text string) string {
	return fmt.Sprintf(`{"candidates":[{"content":{"parts":[{"text":%q}]}}]}`, text)
}

func server(t *testing.T, handler func(n int, w http.ResponseWriter, r *http.Request)) (*Gemini, *int32) {
	t.Helper()
	var calls int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := int(atomic.AddInt32(&calls, 1))
		require.Equal(t, key, r.Header.Get("x-goog-api-key"))
		require.NotContains(t, r.URL.String(), key)
		handler(n, w, r)
	}))
	t.Cleanup(srv.Close)
	g := NewGemini("gemini-3.8-flash")
	g.BaseURL = srv.URL
	g.Backoff = nil // no waiting in tests
	return g, &calls
}

func TestGeminiInvalidKey(t *testing.T) {
	g, _ := server(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(400)
		fmt.Fprint(w, `{"error":{"code":400,"message":"API key not valid. Please pass a valid API key.","status":"INVALID_ARGUMENT","details":[{"reason":"API_KEY_INVALID"}]}}`)
	})
	_, err := g.Analyze(context.Background(), key, "job text")
	require.ErrorIs(t, err, ErrInvalidKey)
}

func TestGeminiQuota(t *testing.T) {
	g, _ := server(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(429)
		fmt.Fprint(w, `{"error":{"code":429,"message":"Resource has been exhausted","status":"RESOURCE_EXHAUSTED"}}`)
	})
	_, err := g.Analyze(context.Background(), key, "job text")
	require.ErrorIs(t, err, ErrQuota)
}

func TestGeminiMalformedThenOK(t *testing.T) {
	g, calls := server(t, func(n int, w http.ResponseWriter, _ *http.Request) {
		if n == 1 {
			fmt.Fprint(w, geminiReply("Sure! Here is the analysis you asked for"))
			return
		}
		fmt.Fprint(w, geminiReply(`{"required":["React"],"niceToHave":["Docker"],"requirements":[{"text":"React","required":true}]}`))
	})
	a, err := g.Analyze(context.Background(), key, "job text")
	require.NoError(t, err)
	require.Equal(t, []string{"React"}, a.Required)
	require.EqualValues(t, 2, *calls)
}

func TestGeminiMalformedTwice(t *testing.T) {
	g, calls := server(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, geminiReply("not json"))
	})
	_, err := g.Analyze(context.Background(), key, "job text")
	require.ErrorIs(t, err, ErrBadResponse)
	require.EqualValues(t, 2, *calls)
}

func TestErrorsNeverContainKey(t *testing.T) {
	g, _ := server(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(500)
		fmt.Fprintf(w, `{"error":{"code":500,"message":"internal error for key %s"}}`, key)
	})
	_, err := g.Analyze(context.Background(), key, "job text")
	require.Error(t, err)
	require.False(t, strings.Contains(err.Error(), "SECRET123"), err.Error())
	require.False(t, errors.Is(err, ErrInvalidKey))
}

func TestFakeReturnsDraftsInOrder(t *testing.T) {
	f := &Fake{Drafts: []TailorDraft{{}, {}}}
	f.Drafts[0].Resume.Headline = "one"
	f.Drafts[1].Resume.Headline = "two"
	d1, _ := f.Tailor(context.Background(), key, TailorRequest{})
	d2, _ := f.Tailor(context.Background(), key, TailorRequest{})
	require.Equal(t, "one", d1.Resume.Headline)
	require.Equal(t, "two", d2.Resume.Headline)
	require.Equal(t, 2, f.TailorCalls)
}

func TestGeminiOverloadedThenOK(t *testing.T) {
	g, calls := server(t, func(n int, w http.ResponseWriter, _ *http.Request) {
		if n == 1 {
			w.WriteHeader(503)
			fmt.Fprint(w, `{"error":{"code":503,"message":"The model is overloaded.","status":"UNAVAILABLE"}}`)
			return
		}
		fmt.Fprint(w, geminiReply(`{"required":[],"niceToHave":[],"requirements":[]}`))
	})
	_, err := g.Analyze(context.Background(), key, "job")
	require.NoError(t, err)
	require.EqualValues(t, 2, *calls)
}

func busy(w http.ResponseWriter) {
	w.WriteHeader(503)
	fmt.Fprint(w, `{"error":{"code":503,"message":"This model is currently experiencing high demand.","status":"UNAVAILABLE"}}`)
}

func TestGeminiBusyFallsBackToLiteModel(t *testing.T) {
	var models []string
	g, _ := server(t, func(_ int, w http.ResponseWriter, r *http.Request) {
		models = append(models, r.URL.Path)
		if strings.Contains(r.URL.Path, "flash-lite") {
			fmt.Fprint(w, geminiReply(`{"required":[],"niceToHave":[],"requirements":[]}`))
			return
		}
		busy(w)
	})
	_, err := g.Analyze(context.Background(), key, "job")
	require.NoError(t, err)
	require.Len(t, models, 3)
	require.Contains(t, models[2], "gemini-3.5-flash-lite")
}

func TestGeminiBusyEverywhere(t *testing.T) {
	g, calls := server(t, func(_ int, w http.ResponseWriter, _ *http.Request) { busy(w) })
	_, err := g.Analyze(context.Background(), key, "job")
	require.ErrorIs(t, err, ErrBusy)
	require.EqualValues(t, 3, *calls)
}

func TestGeminiSendsTodaysDate(t *testing.T) {
	var body string
	g, _ := server(t, func(_ int, w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		body = string(b)
		fmt.Fprint(w, geminiReply(`{"level":"good","reason":"","met":[],"partial":[],"missing":[],"requiredMet":0,"requiredTotal":0}`))
	})
	g.Now = func() time.Time { return time.Date(2026, 11, 29, 9, 0, 0, 0, time.UTC) }
	_, err := g.Fit(context.Background(), key, ats.JobAnalysis{}, profile.Profile{}, profile.HonestyRules{})
	require.NoError(t, err)
	require.Contains(t, body, "Today's date is 29 November 2026")
	require.Contains(t, body, `"thinkingConfig":{"thinkingLevel":"low"}`)
}

func TestGeminiCheckupQuestions(t *testing.T) {
	g, _ := server(t, func(_ int, w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		require.Contains(t, string(b), "Founder")
		fmt.Fprint(w, geminiReply(`{"questions":[{"id":"q1","topic":"Reality check","text":"Did you lead other developers?","quote":"Founder & Technical Lead","multi":false,"options":[{"label":"No, I built it myself","hint":"We'll use a solo title"}]}]}`))
	})
	qs, err := g.Questions(context.Background(), key, profile.Profile{Experience: []profile.Experience{{Title: "Founder & Technical Lead"}}})
	require.NoError(t, err)
	require.Len(t, qs, 1)
	require.Equal(t, "Reality check", qs[0].Topic)
	require.Equal(t, "No, I built it myself", qs[0].Options[0].Label)
}

func TestGeminiApplyAnswers(t *testing.T) {
	g, _ := server(t, func(_ int, w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		require.Contains(t, string(b), "I built it myself")
		fmt.Fprint(w, geminiReply(`{"profile":{"contact":{"fullName":"Oak"},"experience":[{"company":"Shal Phyoke","title":"Founder & Web Developer","start":"Aug 2024","end":"Present"}]},"rules":{"bannedPhrases":["technical lead"],"pageLimit":1}}`))
	})
	res, err := g.ApplyAnswers(context.Background(), key, profile.Profile{}, []Answer{{Question: "Did you lead other developers?", Chosen: []string{"No, I built it myself"}}})
	require.NoError(t, err)
	require.Equal(t, "Founder & Web Developer", res.Profile.Experience[0].Title)
	require.Equal(t, []string{"technical lead"}, res.Rules.BannedPhrases)
}
