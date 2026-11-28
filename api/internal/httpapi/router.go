package httpapi

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"jobbi/api/internal/auth"
	"jobbi/api/internal/store"
)

// Deps holds everything handlers need. Later tasks add fields.
type Deps struct {
	Store *store.Store
}

type handlers struct {
	st *store.Store
}

func NewRouter(d Deps) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery())
	h := &handlers{st: d.Store}

	api := r.Group("/api")
	api.GET("/healthz", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"ok": true}) })
	if d.Store == nil {
		return r
	}
	api.POST("/auth/login", h.login)
	api.POST("/auth/logout", h.logout)

	priv := api.Group("", auth.Require(d.Store))
	priv.GET("/me", h.me)
	return r
}
