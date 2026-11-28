package httpapi

import (
	"log"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"

	"jobbi/api/internal/auth"
	"jobbi/api/internal/store"
	"jobbi/api/internal/tailor"
)

// Deps holds everything handlers need. Later tasks add fields.
type Deps struct {
	Store  *store.Store
	Tailor tailor.Service
	Logger *log.Logger // defaults to stderr
}

type handlers struct {
	st     *store.Store
	tailor tailor.Service
	log    *log.Logger
}

func NewRouter(d Deps) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	if d.Logger == nil {
		d.Logger = log.New(os.Stderr, "", log.LstdFlags)
	}
	r.Use(requestLogger(d.Logger), recovery(d.Logger))
	h := &handlers{st: d.Store, tailor: d.Tailor, log: d.Logger}

	api := r.Group("/api")
	api.GET("/healthz", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"ok": true}) })
	if d.Store == nil {
		return r
	}
	api.POST("/auth/login", h.login)
	api.POST("/auth/logout", h.logout)

	priv := api.Group("", auth.Require(d.Store))
	priv.GET("/me", h.me)
	priv.GET("/profile", h.getProfile)
	priv.PUT("/profile", h.putProfile)
	priv.GET("/honesty-rules", h.getRules)
	priv.PUT("/honesty-rules", h.putRules)
	priv.POST("/tailorings", h.createTailoring)
	priv.GET("/tailorings", h.listTailorings)
	priv.GET("/tailorings/:id", h.getTailoring)
	priv.GET("/tailorings/:id/pdf", h.tailoringPDF)
	priv.PUT("/tailorings/:id/resume", h.updateResume)
	priv.POST("/tailorings/:id/proofread", h.proofread)
	priv.POST("/checkup/parse", h.checkupParse)
	priv.POST("/checkup/finish", h.checkupFinish)
	return r
}
