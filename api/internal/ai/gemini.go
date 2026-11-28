package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"jobbi/api/internal/ats"
	"jobbi/api/internal/profile"
)

// Gemini calls the Gemini REST API (generateContent) in JSON mode.
type Gemini struct {
	Model    string
	Fallback string          // used for one last try when Model is overloaded
	Backoff  []time.Duration // wait before retry n
	BaseURL  string
	Timeout  time.Duration
	HTTP     *http.Client
	Now      func() time.Time
}

func NewGemini(model string) *Gemini {
	return &Gemini{
		Model: model, Fallback: "gemini-3.5-flash-lite", Backoff: []time.Duration{2 * time.Second, 6 * time.Second},
		BaseURL: "https://generativelanguage.googleapis.com", Timeout: 120 * time.Second, HTTP: &http.Client{}, Now: time.Now,
	}
}

var (
	errRetryable = errors.New("retryable")
	errBusy      = fmt.Errorf("overloaded: %w", errRetryable)
)

// generate runs one prompt and decodes the JSON reply into out. Malformed
// replies and timeouts get one retry; an overloaded model gets a waited retry
// and then one try on the fallback model.
func (g *Gemini) generate(ctx context.Context, key, system, user string, schema map[string]any, out any) error {
	if g.Now != nil {
		system = "Today's date is " + g.Now().Format("2 January 2006") + ".\n" + system
	}
	var last error
	for attempt := 0; ; attempt++ {
		model := g.Model
		if attempt == 2 {
			model = g.Fallback
		}
		err := g.once(ctx, key, model, system, user, schema, out)
		if err == nil {
			return nil
		}
		if !errors.Is(err, errRetryable) {
			return err
		}
		last = err
		max := 2
		if errors.Is(err, errBusy) && g.Fallback != "" {
			max = 3
		}
		if attempt+1 >= max {
			break
		}
		if attempt < len(g.Backoff) {
			select {
			case <-time.After(g.Backoff[attempt]):
			case <-ctx.Done():
				return ctx.Err()
			}
		}
	}
	if errors.Is(last, errBusy) {
		return ErrBusy
	}
	return fmt.Errorf("%w (%v)", ErrBadResponse, strings.TrimSuffix(last.Error(), ": retryable"))
}

func (g *Gemini) once(ctx context.Context, key, model, system, user string, schema map[string]any, out any) error {
	// Low thinking keeps Gemini 3 thinking models fast enough for an interactive request.
	cfg := map[string]any{"responseMimeType": "application/json", "temperature": 0.3, "thinkingConfig": map[string]any{"thinkingLevel": "low"}}
	if schema != nil {
		cfg["responseSchema"] = schema
	}
	body, _ := json.Marshal(map[string]any{
		"systemInstruction": map[string]any{"parts": []any{map[string]any{"text": system}}},
		"contents":          []any{map[string]any{"role": "user", "parts": []any{map[string]any{"text": user}}}},
		"generationConfig":  cfg,
	})
	ctx, cancel := context.WithTimeout(ctx, g.Timeout)
	defer cancel()
	url := fmt.Sprintf("%s/v1beta/models/%s:generateContent", g.BaseURL, model)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-goog-api-key", key)
	resp, err := g.HTTP.Do(req)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			return fmt.Errorf("timed out: %w", errRetryable)
		}
		return fmt.Errorf("calling the AI provider failed: %s", redact(err.Error(), key))
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if resp.StatusCode != http.StatusOK {
		return apiError(resp.StatusCode, raw, key)
	}
	var env struct {
		Candidates []struct {
			Content struct {
				Parts []struct {
					Text string `json:"text"`
				} `json:"parts"`
			} `json:"content"`
		} `json:"candidates"`
	}
	if err := json.Unmarshal(raw, &env); err != nil || len(env.Candidates) == 0 || len(env.Candidates[0].Content.Parts) == 0 {
		return fmt.Errorf("empty reply (%.200q): %w", string(raw), errRetryable)
	}
	text := strings.TrimSpace(env.Candidates[0].Content.Parts[0].Text)
	text = strings.TrimSuffix(strings.TrimPrefix(strings.TrimPrefix(text, "```json"), "```"), "```")
	if err := json.Unmarshal([]byte(text), out); err != nil {
		return fmt.Errorf("reply was not valid JSON (%v; %d chars, starts %.80q): %w", err, len(text), text, errRetryable)
	}
	return nil
}

func apiError(status int, raw []byte, key string) error {
	var e struct {
		Error struct {
			Message string `json:"message"`
			Status  string `json:"status"`
		} `json:"error"`
	}
	_ = json.Unmarshal(raw, &e)
	msg := redact(e.Error.Message, key)
	switch {
	case status == 401 || status == 403 || strings.Contains(string(raw), "API_KEY_INVALID") || strings.Contains(msg, "API key not valid"):
		return ErrInvalidKey
	case status == 429:
		return ErrQuota
	case status == 503:
		return fmt.Errorf("AI provider error %d: %s: %w", status, msg, errBusy)
	case status >= 500:
		return fmt.Errorf("AI provider error %d: %s: %w", status, msg, errRetryable)
	default:
		return fmt.Errorf("AI provider error %d: %s", status, msg)
	}
}

func redact(s, key string) string {
	if key == "" {
		return s
	}
	return strings.ReplaceAll(s, key, "[redacted]")
}

var (
	strList = map[string]any{"type": "ARRAY", "items": map[string]any{"type": "STRING"}}

	analysisSchema = map[string]any{
		"type": "OBJECT",
		"properties": map[string]any{
			"required":   strList,
			"niceToHave": strList,
			"requirements": map[string]any{"type": "ARRAY", "items": map[string]any{
				"type":       "OBJECT",
				"properties": map[string]any{"text": map[string]any{"type": "STRING"}, "required": map[string]any{"type": "BOOLEAN"}},
				"required":   []string{"text", "required"},
			}},
		},
		"required": []string{"required", "niceToHave", "requirements"},
	}

	fitSchema = map[string]any{
		"type": "OBJECT",
		"properties": map[string]any{
			"level":         map[string]any{"type": "STRING", "enum": []string{"strong", "good", "stretch", "long_shot"}},
			"reason":        map[string]any{"type": "STRING"},
			"met":           strList,
			"partial":       strList,
			"missing":       strList,
			"requiredMet":   map[string]any{"type": "INTEGER"},
			"requiredTotal": map[string]any{"type": "INTEGER"},
		},
		"required": []string{"level", "reason", "met", "partial", "missing", "requiredMet", "requiredTotal"},
	}
)

func (g *Gemini) Analyze(ctx context.Context, key, jd string) (ats.JobAnalysis, error) {
	var a ats.JobAnalysis
	err := g.generate(ctx, key, analyzeSystem, "Job description:\n"+jd, analysisSchema, &a)
	return a, err
}

func (g *Gemini) Fit(ctx context.Context, key string, a ats.JobAnalysis, p profile.Profile, r profile.HonestyRules) (FitVerdict, error) {
	in, _ := json.Marshal(map[string]any{"analysis": a, "profile": p, "honestyRules": r})
	var v FitVerdict
	err := g.generate(ctx, key, fitSystem, string(in), fitSchema, &v)
	return v, err
}

func (g *Gemini) Tailor(ctx context.Context, key string, req TailorRequest) (TailorDraft, error) {
	rule, ok := intensityRules[req.Intensity]
	if !ok {
		return TailorDraft{}, fmt.Errorf("unknown intensity %q", req.Intensity)
	}
	payload := map[string]any{"intensity": rule, "analysis": req.Analysis, "profile": req.Profile, "honestyRules": req.Rules}
	if len(req.Feedback) > 0 {
		payload["fixTheseProblemsFromYourLastDraft"] = req.Feedback
	}
	in, _ := json.Marshal(payload)
	var d TailorDraft
	err := g.generate(ctx, key, tailorSystem, string(in), nil, &d)
	return d, err
}

func (g *Gemini) Proofread(ctx context.Context, key string, r profile.Profile) (ProofreadResult, error) {
	in, _ := json.Marshal(r)
	var out ProofreadResult
	err := g.generate(ctx, key, proofreadSystem, string(in), nil, &out)
	return out, err
}
