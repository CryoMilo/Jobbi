package main

import (
	"log"
	"os"

	"jobbi/api/internal/ai"
	"jobbi/api/internal/ats"
	"jobbi/api/internal/httpapi"
	"jobbi/api/internal/pdf"
	"jobbi/api/internal/store"
	"jobbi/api/internal/tailor"
)

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func provider() ai.Provider {
	if os.Getenv("JOBBI_AI") == "fake" {
		// End-to-end tests: deterministic answers, no network, any key accepted.
		return &ai.Fake{
			Analysis: ats.JobAnalysis{Required: []string{"React", "HTML", "CSS", "Git", "C#"}, NiceToHave: []string{"Tailwind CSS"}},
			Verdict:  ai.FitVerdict{Level: "good", Reason: "Your weakest spot is C#, which isn't in your profile.", RequiredMet: 4, RequiredTotal: 5},
		}
	}
	return ai.NewGemini(env("JOBBI_GEMINI_MODEL", "gemini-3.8-flash"))
}

func main() {
	dsn := os.Getenv("JOBBI_DSN")
	if err := store.Migrate(dsn); err != nil {
		log.Fatalf("migrate: %v", err)
	}
	st, err := store.Open(dsn)
	if err != nil {
		log.Fatalf("db: %v", err)
	}
	defer st.Close()

	svc := tailor.Service{
		AI:    provider(),
		PDF:   pdf.NewChromeRenderer(env("JOBBI_CHROME_URL", "http://chrome:9222")),
		Text:  pdf.Text,
		Pages: pdf.Pages,
	}
	r := httpapi.NewRouter(httpapi.Deps{Store: st, Tailor: svc})
	log.Println("jobbi api listening on :8080")
	log.Fatal(r.Run(":8080"))
}
