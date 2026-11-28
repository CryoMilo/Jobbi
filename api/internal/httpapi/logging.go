package httpapi

import (
	"log"
	"time"

	"github.com/gin-gonic/gin"
)

// requestLogger logs method, path, status and duration only. It never logs
// headers, query strings or bodies, so the X-AI-Key header can't leak.
func requestLogger(l *log.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		l.Printf("%s %s %d %s", c.Request.Method, c.Request.URL.Path, c.Writer.Status(), time.Since(start).Round(time.Millisecond))
	}
}

// recovery turns panics into a 500 and logs only method, path and the panic
// value. gin.Recovery dumps request headers, which would include X-AI-Key.
func recovery(l *log.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if rec := recover(); rec != nil {
				l.Printf("panic: %v on %s %s", rec, c.Request.Method, c.Request.URL.Path)
				WriteError(c, 500, "internal", "Something went wrong.")
			}
		}()
		c.Next()
	}
}
