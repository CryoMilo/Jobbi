package httpapi

import (
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"jobbi/api/internal/auth"
	"jobbi/api/internal/store"
)

func (h *handlers) login(c *gin.Context) {
	var in struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		WriteError(c, http.StatusBadRequest, "bad_request", "Send an email and password.")
		return
	}
	u, err := h.st.UserByEmail(c.Request.Context(), in.Email)
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		WriteError(c, http.StatusInternalServerError, "internal", "Something went wrong.")
		return
	}
	if err != nil || !auth.CheckPassword(u.PasswordHash, in.Password) {
		WriteError(c, http.StatusUnauthorized, "invalid_credentials", "That email and password don't match.")
		return
	}
	_ = h.st.DeleteExpiredSessions(c.Request.Context(), time.Now().UTC()) // housekeeping; a failure here must not block login
	token, hash := auth.NewToken()
	if err := h.st.CreateSession(c.Request.Context(), u.ID, hash, time.Now().UTC().Add(auth.SessionTTL)); err != nil {
		WriteError(c, http.StatusInternalServerError, "internal", "Something went wrong.")
		return
	}
	auth.SetCookie(c, token, int(auth.SessionTTL.Seconds()))
	c.Status(http.StatusNoContent)
}

func (h *handlers) logout(c *gin.Context) {
	if token, err := c.Cookie(auth.CookieName); err == nil {
		_ = h.st.DeleteSession(c.Request.Context(), auth.HashToken(token))
	}
	auth.SetCookie(c, "", -1)
	c.Status(http.StatusNoContent)
}

func (h *handlers) me(c *gin.Context) {
	u, err := h.st.UserByID(c.Request.Context(), auth.UserID(c))
	if err != nil {
		WriteError(c, http.StatusUnauthorized, "unauthorized", "Please log in.")
		return
	}
	c.JSON(http.StatusOK, gin.H{"email": u.Email})
}
