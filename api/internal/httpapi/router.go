package httpapi

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Deps holds everything handlers need. Later tasks add fields.
type Deps struct{}

func NewRouter(d Deps) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery())
	api := r.Group("/api")
	api.GET("/healthz", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"ok": true}) })
	return r
}
