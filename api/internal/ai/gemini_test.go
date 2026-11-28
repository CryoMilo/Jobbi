package ai

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/require"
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
	g := NewGemini("gemini-2.5-flash")
	g.BaseURL = srv.URL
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
