package httpapi

import (
	"bytes"
	"log"
	"net/http"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestLoggerNeverPrintsKey(t *testing.T) {
	var buf bytes.Buffer
	s := newTestServer(t, func(d *Deps) { d.Logger = log.New(&buf, "", 0) })
	s.do(http.MethodGet, "/api/healthz?x=1", map[string]string{"k": "v"}, map[string]string{"X-AI-Key": "sk-test-SECRET123"})
	require.Contains(t, buf.String(), "/api/healthz")
	require.NotContains(t, buf.String(), "SECRET123")
}

func TestPanicNeverPrintsKey(t *testing.T) {
	var buf bytes.Buffer
	s := newTestServer(t, func(d *Deps) { d.Logger = log.New(&buf, "", 0) })
	oldErr := gin.DefaultErrorWriter
	gin.DefaultErrorWriter = &buf
	defer func() { gin.DefaultErrorWriter = oldErr }()
	s.r.GET("/api/boom", func(*gin.Context) { panic("boom") })
	w := s.do(http.MethodGet, "/api/boom", nil, map[string]string{"X-AI-Key": "sk-test-SECRET123"})
	require.Equal(t, http.StatusInternalServerError, w.Code)
	require.Contains(t, buf.String(), "panic")
	require.NotContains(t, buf.String(), "SECRET123")
}
