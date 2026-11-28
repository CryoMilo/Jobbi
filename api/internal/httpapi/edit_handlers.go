package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"jobbi/api/internal/auth"
	"jobbi/api/internal/profile"
	"jobbi/api/internal/store"
	"jobbi/api/internal/tailor"
)

// recheckInput loads what a tailoring was made from: the profile version, rules, job analysis and synonyms.
func (h *handlers) recheckInput(c *gin.Context, t store.Tailoring, resume profile.Profile) (tailor.RecheckInput, bool) {
	ctx, uid := c.Request.Context(), auth.UserID(c)
	prof, err := h.st.ProfileAt(ctx, uid, t.ProfileVersion)
	if err != nil {
		h.internal(c, err)
		return tailor.RecheckInput{}, false
	}
	rules, err := h.st.Rules(ctx, uid)
	if err != nil {
		h.internal(c, err)
		return tailor.RecheckInput{}, false
	}
	in := tailor.RecheckInput{Resume: resume, Profile: prof, Rules: rules}
	_ = json.Unmarshal(t.Analysis, &in.Analysis)
	_ = json.Unmarshal(t.Synonyms, &in.Synonyms)
	return in, true
}

// saveRecheck stores the rechecked resume and writes the updated tailoring.
func (h *handlers) saveRecheck(c *gin.Context, t store.Tailoring, res tailor.RunResult, changes []string) {
	violations := res.Violations
	if violations == nil {
		violations = []tailor.Violation{}
	}
	t.Resume, t.Coverage, t.Violations, t.PDF, t.Pages = res.Resume, mustJSON(res.Coverage), mustJSON(violations), res.PDF, res.Pages
	if err := h.st.UpdateTailoring(c.Request.Context(), auth.UserID(c), t.ID, t); err != nil {
		h.internal(c, err)
		return
	}
	body := gin.H{
		"id": t.ID, "company": t.Company, "title": t.Title, "intensity": t.Intensity,
		"resume": t.Resume, "fit": t.Fit, "coverage": t.Coverage, "violations": violations,
		"synonyms": orEmpty(t.Synonyms, "[]"), "pages": t.Pages,
	}
	if changes != nil {
		body["changes"] = changes
	}
	c.JSON(http.StatusOK, body)
}

func (h *handlers) invalidResume(c *gin.Context, err error) bool {
	if errors.Is(err, tailor.ErrInvalidResume) {
		WriteError(c, http.StatusBadRequest, "invalid_resume", "Keep at least one job or project, each with its start date.")
		return true
	}
	return false
}

// updateResume saves the user's manual edits after re-running the honesty check.
func (h *handlers) updateResume(c *gin.Context) {
	t, ok := h.loadTailoring(c)
	if !ok {
		return
	}
	var resume profile.Profile
	if err := c.ShouldBindJSON(&resume); err != nil {
		WriteError(c, http.StatusBadRequest, "invalid_resume", "That isn't a valid resume.")
		return
	}
	in, ok := h.recheckInput(c, t, resume)
	if !ok {
		return
	}
	res, err := h.tailor.Recheck(c.Request.Context(), in)
	if h.invalidResume(c, err) {
		return
	}
	if err != nil {
		h.internal(c, err)
		return
	}
	h.saveRecheck(c, t, res, nil)
}

// proofread asks the AI to fix spelling and typos only, then rechecks and saves.
func (h *handlers) proofread(c *gin.Context) {
	key := strings.TrimSpace(c.GetHeader("X-AI-Key"))
	if key == "" {
		WriteError(c, http.StatusBadRequest, "ai_key_missing", "Add your Gemini key to check spelling.")
		return
	}
	t, ok := h.loadTailoring(c)
	if !ok {
		return
	}
	in, ok := h.recheckInput(c, t, t.Resume)
	if !ok {
		return
	}
	res, changes, err := h.tailor.Proofread(c.Request.Context(), key, in)
	if h.aiError(c, err) {
		return
	}
	if err != nil {
		h.internal(c, err)
		return
	}
	h.saveRecheck(c, t, res, changes)
}
