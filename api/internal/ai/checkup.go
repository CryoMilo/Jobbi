package ai

import (
	"context"
	"encoding/json"

	"jobbi/api/internal/profile"
)

// Check-up onboarding: resume text → profile → questions → answers → profile + honesty rules.

type Option struct {
	Label string `json:"label"`
	Hint  string `json:"hint"`
}

type Question struct {
	ID      string   `json:"id"`
	Topic   string   `json:"topic"`
	Text    string   `json:"text"`
	Quote   string   `json:"quote"`
	Multi   bool     `json:"multi"`
	Options []Option `json:"options"`
}

type Answer struct {
	Question string   `json:"question"`
	Chosen   []string `json:"chosen"`
	Other    string   `json:"other"`
}

type CheckupResult struct {
	Profile profile.Profile      `json:"profile"`
	Rules   profile.HonestyRules `json:"rules"`
}

const extractSystem = `You turn the plain text of a resume into JSON. Copy facts exactly as written; do not improve, reword, add or guess anything.
Return JSON in this shape: {"contact":{"fullName","location","phone","email","linkedIn","portfolio"},"headline","summary","skills":[{"name","items":[]}],"experience":[{"company","title","location","start","end","bullets":[]}],"projects":[{"name","stack":[],"bullets":[]}],"education":[{"degree","school","location","end","gpa","notes":[]}],"additional":[],"factBank":[]}.
Use "" or [] for anything the resume doesn't have. Dates stay as written (e.g. "Aug 2024", "Present"). Leave draft notes or instructions found in the text (e.g. "if you have a number — otherwise cut this clause") inside the text where they appear; the check-up will ask about them.`

const questionsSystem = `You run a short check-up on a job seeker's resume so a tailoring tool never says anything untrue about them.
Write 4 to 10 questions specific to this resume, most important first. Cover, only where they apply:
- target roles: what kinds of jobs they are applying for (multi: true, 3-5 options inferred from the resume);
- reality check: titles, leadership, team sizes, metrics, "full-stack" or skills with no supporting experience that look inflated — quote the claim in "quote";
- skill confidence: for listed skills with no visible use in bullets, ask whether they used it in production, used it some, or are only familiar;
- missing info a resume should have (e.g. graduation date, vague bullets);
- leftover draft notes or instructions in the text;
- length: one page or two.
Each question: short plain "text", "topic" (2-3 words), 2-4 "options" each with a short "label" and a one-line "hint" saying what Jobbi will do. Never invent facts in options; options describe possible truths for the user to pick.`

const applySystem = `You update a resume profile and honesty rules from a job seeker's check-up answers.
Use only facts from the profile JSON and the answers. Never invent skills, numbers, titles, dates or claims.
Apply each answer: correct inflated titles or claims (e.g. a solo builder becomes "Founder & Web Developer", not "Technical Lead"), add missing facts the user typed, remove leftover draft notes, keep everything else exactly as it was.
Build honesty rules: "bannedPhrases" for wording the user said is untrue (e.g. "technical lead", "full-stack"); "skillConfidence" mapping skills to "production", "used" or "familiar" from their answers; "contextFacts" for short truths tailoring must not contradict; "pageLimit" 1 or 2; "synonyms" [].
Return JSON: {"profile": <profile JSON in the same shape>, "rules": {"bannedPhrases":[],"skillConfidence":{},"contextFacts":[],"synonyms":[],"pageLimit":1}}.`

var questionsSchema = map[string]any{
	"type": "OBJECT",
	"properties": map[string]any{"questions": map[string]any{"type": "ARRAY", "items": map[string]any{
		"type": "OBJECT",
		"properties": map[string]any{
			"id": map[string]any{"type": "STRING"}, "topic": map[string]any{"type": "STRING"}, "text": map[string]any{"type": "STRING"},
			"quote": map[string]any{"type": "STRING"}, "multi": map[string]any{"type": "BOOLEAN"},
			"options": map[string]any{"type": "ARRAY", "items": map[string]any{"type": "OBJECT",
				"properties": map[string]any{"label": map[string]any{"type": "STRING"}, "hint": map[string]any{"type": "STRING"}},
				"required":   []string{"label", "hint"}}},
		},
		"required": []string{"id", "topic", "text", "multi", "options"},
	}}},
	"required": []string{"questions"},
}

func (g *Gemini) ExtractProfile(ctx context.Context, key, resumeText string) (profile.Profile, error) {
	var p profile.Profile
	err := g.generate(ctx, key, extractSystem, "Resume text:\n"+resumeText, nil, &p)
	return p, err
}

func (g *Gemini) Questions(ctx context.Context, key string, p profile.Profile) ([]Question, error) {
	in, _ := json.Marshal(p)
	var out struct {
		Questions []Question `json:"questions"`
	}
	err := g.generate(ctx, key, questionsSystem, string(in), questionsSchema, &out)
	return out.Questions, err
}

func (g *Gemini) ApplyAnswers(ctx context.Context, key string, p profile.Profile, answers []Answer) (CheckupResult, error) {
	in, _ := json.Marshal(map[string]any{"profile": p, "answers": answers})
	var out CheckupResult
	err := g.generate(ctx, key, applySystem, string(in), nil, &out)
	return out, err
}

func (f *Fake) ExtractProfile(context.Context, string, string) (profile.Profile, error) {
	return f.Extracted, f.Err
}

func (f *Fake) Questions(context.Context, string, profile.Profile) ([]Question, error) {
	return f.CheckupQuestions, f.Err
}

func (f *Fake) ApplyAnswers(_ context.Context, _ string, p profile.Profile, _ []Answer) (CheckupResult, error) {
	if f.Err != nil {
		return CheckupResult{}, f.Err
	}
	if f.Applied.Profile.Contact.FullName == "" {
		return CheckupResult{Profile: p, Rules: profile.HonestyRules{PageLimit: 1}}, nil
	}
	return f.Applied, nil
}
