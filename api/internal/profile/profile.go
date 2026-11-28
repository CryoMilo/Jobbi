// Package profile holds the master resume (Profile) and the user's honesty rules.
// A tailored resume uses the same Profile shape.
package profile

type Contact struct {
	FullName  string `json:"fullName"`
	Location  string `json:"location"`
	Phone     string `json:"phone"`
	Email     string `json:"email"`
	LinkedIn  string `json:"linkedIn"`
	Portfolio string `json:"portfolio"`
}

type SkillGroup struct {
	Name  string   `json:"name"`
	Items []string `json:"items"`
}

type Experience struct {
	Company  string   `json:"company"`
	Title    string   `json:"title"`
	Location string   `json:"location"`
	Start    string   `json:"start"`
	End      string   `json:"end"`
	Bullets  []string `json:"bullets"`
}

type Project struct {
	Name    string   `json:"name"`
	Stack   []string `json:"stack"`
	Bullets []string `json:"bullets"`
}

type Education struct {
	Degree   string   `json:"degree"`
	School   string   `json:"school"`
	Location string   `json:"location"`
	End      string   `json:"end"`
	GPA      string   `json:"gpa"`
	Notes    []string `json:"notes"`
}

type Profile struct {
	Contact    Contact      `json:"contact"`
	Headline   string       `json:"headline"`
	Summary    string       `json:"summary"`
	Skills     []SkillGroup `json:"skills"`
	Experience []Experience `json:"experience"`
	Projects   []Project    `json:"projects"`
	Education  []Education  `json:"education"`
	Additional []string     `json:"additional"`
	FactBank   []string     `json:"factBank"`
}

// Confidence is how much a skill may be claimed: "production" | "used" | "familiar".
type Confidence string

const (
	Production Confidence = "production"
	Used       Confidence = "used"
	Familiar   Confidence = "familiar"
)

type Synonym struct {
	JobTerm      string `json:"jobTerm"`
	ProfileSkill string `json:"profileSkill"`
}

type HonestyRules struct {
	BannedPhrases   []string              `json:"bannedPhrases"`
	SkillConfidence map[string]Confidence `json:"skillConfidence"`
	ContextFacts    []string              `json:"contextFacts"`
	Synonyms        []Synonym             `json:"synonyms"`
	PageLimit       int                   `json:"pageLimit"`
}

// AllSkills returns every skill item across groups, in order.
func (p Profile) AllSkills() []string {
	var out []string
	for _, g := range p.Skills {
		out = append(out, g.Items...)
	}
	return out
}
