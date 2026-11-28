package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"

	"jobbi/api/internal/auth"
	"jobbi/api/internal/profile"
	"jobbi/api/internal/store"
)

type testServer struct {
	t      *testing.T
	r      *gin.Engine
	st     *store.Store
	cookie *http.Cookie
}

func newTestServer(t *testing.T, mod func(*Deps)) *testServer {
	t.Helper()
	dsn := os.Getenv("JOBBI_TEST_DSN")
	require.NotEmpty(t, dsn, "run via make test-api")
	require.NoError(t, store.Migrate(dsn))
	require.NoError(t, store.MigrateDown(dsn))
	require.NoError(t, store.Migrate(dsn))
	st, err := store.Open(dsn)
	require.NoError(t, err)
	t.Cleanup(func() { st.Close() })
	d := Deps{Store: st}
	if mod != nil {
		mod(&d)
	}
	return &testServer{t: t, r: NewRouter(d), st: st}
}

func (s *testServer) addUser(email, pw string) int64 {
	h, err := auth.HashPassword(pw)
	require.NoError(s.t, err)
	id, err := s.st.CreateUser(context.Background(), email, h)
	require.NoError(s.t, err)
	return id
}

func (s *testServer) do(method, path string, body any, headers map[string]string) *httptest.ResponseRecorder {
	var buf bytes.Buffer
	if body != nil {
		require.NoError(s.t, json.NewEncoder(&buf).Encode(body))
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	if s.cookie != nil {
		req.AddCookie(s.cookie)
	}
	w := httptest.NewRecorder()
	s.r.ServeHTTP(w, req)
	for _, c := range w.Result().Cookies() {
		if c.Name == "jobbi_session" {
			s.cookie = c
		}
	}
	return w
}

// login creates a user and logs in, keeping the session cookie.
func (s *testServer) login(email string) int64 {
	id := s.addUser(email, "pw-123456")
	w := s.do(http.MethodPost, "/api/auth/login", map[string]string{"email": email, "password": "pw-123456"}, nil)
	require.Equal(s.t, http.StatusNoContent, w.Code)
	return id
}

func fixtureProfile(t *testing.T) profile.Profile {
	t.Helper()
	b, err := os.ReadFile("../../testdata/profile_example.json")
	require.NoError(t, err)
	var p profile.Profile
	require.NoError(t, json.Unmarshal(b, &p))
	return p
}

func errCode(t *testing.T, w *httptest.ResponseRecorder) string {
	t.Helper()
	var body struct {
		Error struct{ Code string } `json:"error"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body), w.Body.String())
	return body.Error.Code
}
