package httpapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"jobbi/api/internal/ai"
	"jobbi/api/internal/ats"
	"jobbi/api/internal/auth"
	"jobbi/api/internal/pdf"
	"jobbi/api/internal/store"
	"jobbi/api/internal/tailor"
)

type createTailoringIn struct {
	Company        string `json:"company"`
	Title          string `json:"title"`
	JobDescription string `json:"jobDescription"`
	Intensity      string `json:"intensity"`
}

func mustJSON(v any) json.RawMessage {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return b
}

func (h *handlers) createTailoring(c *gin.Context) {
	key := strings.TrimSpace(c.GetHeader("X-AI-Key"))
	if key == "" {
		WriteError(c, http.StatusBadRequest, "ai_key_missing", "Add your Gemini key to tailor a resume.")
		return
	}
	var in createTailoringIn
	if err := c.ShouldBindJSON(&in); err != nil || strings.TrimSpace(in.JobDescription) == "" ||
		strings.TrimSpace(in.Company) == "" || strings.TrimSpace(in.Title) == "" {
		WriteError(c, http.StatusBadRequest, "bad_request", "Add the company, job title and job description.")
		return
	}
	ctx, uid := c.Request.Context(), auth.UserID(c)
	version, prof, err := h.st.LatestProfile(ctx, uid)
	if errors.Is(err, store.ErrNotFound) {
		WriteError(c, http.StatusConflict, "no_profile", "Add your profile before tailoring.")
		return
	}
	if err != nil {
		h.internal(c, err)
		return
	}
	rules, err := h.st.Rules(ctx, uid)
	if err != nil {
		h.internal(c, err)
		return
	}
	res, err := h.tailor.Run(ctx, tailor.RunInput{Key: key, JobDescription: in.JobDescription, Intensity: in.Intensity, Profile: prof, Rules: rules})
	if h.aiError(c, err) {
		return
	}
	switch {
	case errors.Is(err, tailor.ErrJobTooLong):
		WriteError(c, http.StatusBadRequest, "job_too_long", "That's over 20,000 characters. Paste just the job description.")
		return
	case errors.Is(err, tailor.ErrBadIntensity):
		WriteError(c, http.StatusBadRequest, "bad_intensity", "Pick Strict, Balanced or Stretch.")
		return
	case err != nil:
		h.internal(c, err)
		return
	}
	violations := res.Violations
	if violations == nil {
		violations = []tailor.Violation{}
	}
	id, err := h.st.SaveTailoring(ctx, uid,
		store.Job{Company: in.Company, Title: in.Title, Description: in.JobDescription, Analysis: mustJSON(res.Analysis)},
		store.Tailoring{
			ProfileVersion: version, Intensity: in.Intensity, Resume: res.Resume,
			Fit: mustJSON(res.Fit), Coverage: mustJSON(res.Coverage), Violations: mustJSON(violations),
			Synonyms: mustJSON(res.Synonyms), PDF: res.PDF, Pages: res.Pages,
		})
	if err != nil {
		h.internal(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{
		"id": id, "resume": res.Resume, "fit": res.Fit, "coverage": res.Coverage,
		"violations": violations, "synonyms": res.Synonyms, "pages": res.Pages,
	})
}

func (h *handlers) listTailorings(c *gin.Context) {
	rows, err := h.st.ListTailorings(c.Request.Context(), auth.UserID(c))
	if err != nil {
		h.internal(c, err)
		return
	}
	out := make([]gin.H, 0, len(rows))
	for _, r := range rows {
		var fit ai.FitVerdict
		var cov ats.CoverageResult
		_ = json.Unmarshal(r.Fit, &fit)
		_ = json.Unmarshal(r.Coverage, &cov)
		out = append(out, gin.H{
			"id": r.ID, "company": r.Company, "title": r.Title, "intensity": r.Intensity,
			"fitLevel": fit.Level, "matched": len(cov.Matched), "total": cov.Total, "blocked": r.Blocked,
			"createdAt": r.CreatedAt.UTC().Format(time.RFC3339),
		})
	}
	c.JSON(http.StatusOK, out)
}

func (h *handlers) loadTailoring(c *gin.Context) (store.Tailoring, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		WriteError(c, http.StatusNotFound, "not_found", "That tailored resume doesn't exist.")
		return store.Tailoring{}, false
	}
	t, err := h.st.GetTailoring(c.Request.Context(), auth.UserID(c), id)
	if errors.Is(err, store.ErrNotFound) {
		WriteError(c, http.StatusNotFound, "not_found", "That tailored resume doesn't exist.")
		return t, false
	}
	if err != nil {
		h.internal(c, err)
		return t, false
	}
	return t, true
}

func orEmpty(b json.RawMessage, empty string) json.RawMessage {
	if len(b) == 0 || string(b) == "null" {
		return json.RawMessage(empty)
	}
	return b
}

func (h *handlers) getTailoring(c *gin.Context) {
	t, ok := h.loadTailoring(c)
	if !ok {
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"id": t.ID, "company": t.Company, "title": t.Title, "jobDescription": t.Description,
		"intensity": t.Intensity, "resume": t.Resume, "fit": t.Fit, "coverage": t.Coverage,
		"violations": orEmpty(t.Violations, "[]"), "synonyms": orEmpty(t.Synonyms, "[]"),
		"pages": t.Pages, "createdAt": t.CreatedAt.UTC().Format(time.RFC3339),
	})
}

func (h *handlers) tailoringPDF(c *gin.Context) {
	t, ok := h.loadTailoring(c)
	if !ok {
		return
	}
	var v []tailor.Violation
	_ = json.Unmarshal(t.Violations, &v)
	if len(v) > 0 {
		WriteError(c, http.StatusConflict, "has_violations", "Fix the flagged lines before downloading.")
		return
	}
	name := strings.ReplaceAll(pdf.FileName(t.Resume), `"`, "")
	c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, name))
	c.Data(http.StatusOK, "application/pdf", t.PDF)
}

func (h *handlers) internal(c *gin.Context, err error) {
	h.log.Printf("internal error on %s %s: %v", c.Request.Method, c.Request.URL.Path, err)
	WriteError(c, http.StatusInternalServerError, "internal", "Something went wrong.")
}

// aiError writes the response for an AI provider failure and reports whether it did.
func (h *handlers) aiError(c *gin.Context, err error) bool {
	switch {
	case errors.Is(err, ai.ErrInvalidKey):
		WriteError(c, http.StatusBadRequest, "ai_key_invalid", "Gemini rejected your key. Paste a new one.")
	case errors.Is(err, ai.ErrBusy):
		WriteError(c, http.StatusServiceUnavailable, "ai_busy", "Gemini is busy right now. It's not your job description. Try again in a minute.")
	case errors.Is(err, ai.ErrQuota):
		WriteError(c, http.StatusTooManyRequests, "ai_quota", "Your Gemini key hit its usage limit. Try again later.")
	case errors.Is(err, ai.ErrBadResponse):
		h.log.Printf("tailoring: unusable AI response: %v", err)
		WriteError(c, http.StatusBadGateway, "ai_bad_response", "Gemini sent back something unusable. Try again.")
	default:
		return false
	}
	return true
}
