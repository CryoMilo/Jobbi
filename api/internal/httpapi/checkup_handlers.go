package httpapi

import (
	"bytes"
	"io"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"jobbi/api/internal/ai"
	"jobbi/api/internal/docx"
	"jobbi/api/internal/pdf"
	"jobbi/api/internal/profile"
)

const maxResumeBytes = 5 << 20

func aiKey(c *gin.Context, why string) (string, bool) {
	key := strings.TrimSpace(c.GetHeader("X-AI-Key"))
	if key == "" {
		WriteError(c, http.StatusBadRequest, "ai_key_missing", "Add your Gemini key to "+why+".")
		return "", false
	}
	return key, true
}

// checkupParse reads an uploaded PDF or DOCX resume, turns it into a profile
// and asks the AI for check-up questions. Nothing is saved yet.
func (h *handlers) checkupParse(c *gin.Context) {
	key, ok := aiKey(c, "run the check-up")
	if !ok {
		return
	}
	fh, err := c.FormFile("resume")
	if err != nil {
		WriteError(c, http.StatusBadRequest, "unsupported_file", "Upload your resume as a PDF or Word (.docx) file.")
		return
	}
	if fh.Size > maxResumeBytes {
		WriteError(c, http.StatusBadRequest, "file_too_large", "That file is over 5 MB. Upload a smaller PDF or .docx.")
		return
	}
	f, err := fh.Open()
	if err != nil {
		h.internal(c, err)
		return
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, maxResumeBytes+1))
	if err != nil {
		h.internal(c, err)
		return
	}
	var text string
	switch {
	case bytes.HasPrefix(b, []byte("%PDF")):
		text, err = pdf.Text(b)
	case bytes.HasPrefix(b, []byte("PK")):
		text, err = docx.Text(b)
	default:
		WriteError(c, http.StatusBadRequest, "unsupported_file", "Upload your resume as a PDF or Word (.docx) file.")
		return
	}
	if err != nil || strings.TrimSpace(text) == "" {
		WriteError(c, http.StatusBadRequest, "unreadable_resume", "Couldn't read any text in that file. If it's a scanned image, export it from Word or Google Docs as a PDF instead.")
		return
	}
	ctx := c.Request.Context()
	p, err := h.tailor.AI.ExtractProfile(ctx, key, text)
	if h.aiError(c, err) {
		return
	}
	if err != nil {
		h.internal(c, err)
		return
	}
	qs, err := h.tailor.AI.Questions(ctx, key, p)
	if h.aiError(c, err) {
		return
	}
	if err != nil {
		h.internal(c, err)
		return
	}
	if qs == nil {
		qs = []ai.Question{}
	}
	c.JSON(http.StatusOK, gin.H{"profile": p, "questions": qs})
}

// checkupFinish applies the answers and returns the profile and honesty rules
// for the user to review. The client saves them with PUT /api/profile and /api/honesty-rules.
func (h *handlers) checkupFinish(c *gin.Context) {
	key, ok := aiKey(c, "run the check-up")
	if !ok {
		return
	}
	var in struct {
		Profile profile.Profile `json:"profile"`
		Answers []ai.Answer     `json:"answers"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		WriteError(c, http.StatusBadRequest, "bad_request", "Send the profile and your answers.")
		return
	}
	res, err := h.tailor.AI.ApplyAnswers(c.Request.Context(), key, in.Profile, in.Answers)
	if err == nil && res.Profile.Validate() != nil {
		err = ai.ErrBadResponse
	}
	if h.aiError(c, err) {
		return
	}
	if err != nil {
		h.internal(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}
