package httpapi

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLoginSetsCookie(t *testing.T) {
	s := newTestServer(t, nil)
	s.addUser("a@example.com", "pw-123456")
	w := s.do(http.MethodPost, "/api/auth/login", map[string]string{"email": "a@example.com", "password": "nope"}, nil)
	require.Equal(t, http.StatusUnauthorized, w.Code)
	require.Equal(t, "invalid_credentials", errCode(t, w))
	require.Nil(t, s.cookie)

	w = s.do(http.MethodPost, "/api/auth/login", map[string]string{"email": "a@example.com", "password": "pw-123456"}, nil)
	require.Equal(t, http.StatusNoContent, w.Code)
	require.NotNil(t, s.cookie)
	require.True(t, s.cookie.HttpOnly)
}

func TestMeRequiresSession(t *testing.T) {
	s := newTestServer(t, nil)
	w := s.do(http.MethodGet, "/api/me", nil, nil)
	require.Equal(t, http.StatusUnauthorized, w.Code)
	require.Equal(t, "unauthorized", errCode(t, w))
	s.login("a@example.com")
	w = s.do(http.MethodGet, "/api/me", nil, nil)
	require.Equal(t, http.StatusOK, w.Code)
	require.JSONEq(t, `{"email":"a@example.com"}`, w.Body.String())
}

func TestLogoutClearsSession(t *testing.T) {
	s := newTestServer(t, nil)
	s.login("a@example.com")
	old := s.cookie
	w := s.do(http.MethodPost, "/api/auth/logout", nil, nil)
	require.Equal(t, http.StatusNoContent, w.Code)
	s.cookie = old // replay the old cookie: the server must reject it
	w = s.do(http.MethodGet, "/api/me", nil, nil)
	require.Equal(t, http.StatusUnauthorized, w.Code)
}
