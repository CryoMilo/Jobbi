package httpapi

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"jobbi/api/internal/auth"
	"jobbi/api/internal/profile"
	"jobbi/api/internal/store"
)

func (h *handlers) getProfile(c *gin.Context) {
	v, p, err := h.st.LatestProfile(c.Request.Context(), auth.UserID(c))
	if errors.Is(err, store.ErrNotFound) {
		WriteError(c, http.StatusNotFound, "no_profile", "You haven't added your profile yet.")
		return
	}
	if err != nil {
		WriteError(c, http.StatusInternalServerError, "internal", "Something went wrong.")
		return
	}
	c.JSON(http.StatusOK, gin.H{"version": v, "profile": p})
}

func (h *handlers) putProfile(c *gin.Context) {
	var p profile.Profile
	if err := c.ShouldBindJSON(&p); err != nil {
		WriteError(c, http.StatusBadRequest, "invalid_profile", "That isn't a valid profile: "+err.Error())
		return
	}
	if err := p.Validate(); err != nil {
		WriteError(c, http.StatusBadRequest, "invalid_profile", err.Error())
		return
	}
	v, err := h.st.SaveProfile(c.Request.Context(), auth.UserID(c), p)
	if err != nil {
		WriteError(c, http.StatusInternalServerError, "internal", "Something went wrong.")
		return
	}
	c.JSON(http.StatusOK, gin.H{"version": v})
}

func (h *handlers) getRules(c *gin.Context) {
	r, err := h.st.Rules(c.Request.Context(), auth.UserID(c))
	if err != nil {
		WriteError(c, http.StatusInternalServerError, "internal", "Something went wrong.")
		return
	}
	c.JSON(http.StatusOK, r)
}

func (h *handlers) putRules(c *gin.Context) {
	var r profile.HonestyRules
	if err := c.ShouldBindJSON(&r); err != nil {
		WriteError(c, http.StatusBadRequest, "invalid_rules", "That isn't valid honesty rules JSON: "+err.Error())
		return
	}
	if err := h.st.SaveRules(c.Request.Context(), auth.UserID(c), r); err != nil {
		WriteError(c, http.StatusInternalServerError, "internal", "Something went wrong.")
		return
	}
	c.Status(http.StatusNoContent)
}
