# Jobbi v1, Plan 1: Core Tailoring Loop Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Oak can log in, load their master profile, paste a job description, and get a fit verdict, ATS keyword coverage, an honesty-checked tailored resume and a one-page PDF, saved to history.

**Architecture:** Next.js (App Router) frontend proxies `/api/*` to a Go (Gin) REST API on the same origin. The Go API stores data in MySQL (sqlc + golang-migrate), calls Gemini with the user's key from the `X-AI-Key` header, validates AI output with a deterministic honesty guardrail, renders PDFs with headless Chrome (chromedp) and reads them back with poppler (`pdftotext`, `pdfinfo`). Everything runs with `docker compose up`.

**Tech Stack:** Go 1.23, Gin, sqlc, golang-migrate, MySQL 8.4, `google.golang.org/genai`, chromedp + `chromedp/headless-shell`, poppler-utils, testify; Next.js 15, TypeScript, Tailwind CSS v4, Vitest + Testing Library, Playwright.

**Spec:** `docs/superpowers/specs/2026-11-28-jobbi-v1-design.md`. UI reference: `DESIGN.md`, `mockups/tailor.html`, `mockups/history.html`. Product rules: `PRODUCT.md`.

**Who builds what (spec §9):** Tasks marked **[Oak]** are hand-written by Oak (Go handlers and the database layer) as small teaching steps; the tests in those tasks are written first, by Claude, as the spec Oak codes against. Tasks marked **[Claude]** are implemented by Claude.

**Out of scope here (Plan 2):** the check-up onboarding wizard and resume upload/parsing, inline editing of tailored lines and "Add to master profile", the page-length shorten loop, rejecting synonyms from the UI, mascot states and seasonal theme switching, duplicate-at-another-intensity.

## Global Constraints

- The AI key is never stored server-side: not in MySQL, not in logs, not in error messages. It arrives per request in the `X-AI-Key` header and lives only in memory for that request (spec §4).
- Every query is scoped by `user_id`; no global-profile shortcuts (spec §4).
- No fabrication: every skill, number, title, company and date in a tailored resume must come from the user's profile or approved synonyms (spec §7.3, anti-goals §3).
- Never annotate resumes with "(personal project)" or "currently learning" (spec §3).
- Resume PDF is ATS-safe: single column, real text, standard headings, no tables/icons/images, no header/footer, hyphenated tokens never wrap (spec §4). Port the layout from `resume/resume.html` (Oak's local, private file), using Arial and the `.nw` no-wrap rule.
- Downloaded file name: `<Full Name> - Resume.pdf` (spec §7.6).
- Job descriptions are English only (spec §4).
- Oak's real resume data is never committed; fixtures use a fictional person (spec §4).
- UI follows DESIGN.md: orange `#FF5A36` only on the single pressable next step, ink `#2B2118` text on it; selection states use ink; Nunito Sans; the resume sheet is never themed.

## Review Focus

1. **Pasted job text with LinkedIn page junk** (nav links, "Show match details", 15k+ characters). Expected: analysis still works; inputs over 20,000 characters are rejected with a clear message, not a silent truncation. Test in Task 9.
2. **AI returns malformed JSON or times out.** Expected: one retry, then error `ai_bad_response` (502) and nothing is saved. Test in Task 7.
3. **Missing, invalid or quota-exhausted Gemini key.** Expected: error `ai_key_invalid` (400) or `ai_quota` (429). The UI shows the bad-key state, and the key never appears in logs. Tests in Tasks 6 and 7.
4. **Skill spelled differently in the job and the profile** ("Node.js" / "NodeJS" / "node js", "CI/CD" / "CICD"). Expected: treated as the same skill by both coverage and the guardrail. Test in Task 8.
5. **A second user's data.** Expected: user B can never read or list user A's profile or tailorings (404, not 403). Test in Task 3.

---

## File Structure

```
docker-compose.yml          web, api, mysql, mysql-test, chrome
Makefile                    up, down, test-api, test-web, e2e, migrate, sqlc
api/
  go.mod                    module github.com/<owner>/jobbi/api
  Dockerfile                go build + poppler-utils
  cmd/jobbi/main.go         server entry: config, DB, router
  cmd/jobbi-admin/main.go   create-user command
  db/migrations/            golang-migrate SQL files
  db/queries/*.sql          sqlc query files
  sqlc.yaml
  internal/db/gen/          sqlc output (generated, committed)
  internal/store/           user-scoped data access over gen
  internal/auth/            passwords, sessions, middleware
  internal/profile/         Profile + HonestyRules types, validation
  internal/ai/              Provider interface, Gemini impl, fake impl
  internal/ats/             normalization, coverage
  internal/tailor/          guardrail + orchestration service
  internal/pdf/             HTML template, chromedp render, text/page tools
  internal/httpapi/         router, handlers, error JSON, logging
  testdata/profile_example.json   fictional person
web/
  app/login/page.tsx
  app/(app)/layout.tsx      top bar + auth guard
  app/(app)/tailor/page.tsx
  app/(app)/history/page.tsx
  app/(app)/profile/page.tsx
  app/globals.css           DESIGN.md tokens
  components/               TopBar, NextButton, IntensityControl, VerdictCard, AtsCard, ResumePreview, KeyChip
  lib/api.ts                typed fetch client
  lib/aiKey.ts              localStorage key helpers
  next.config.ts            rewrites /api/* -> http://api:8080/api/*
  e2e/tailor.spec.ts
```

---

### Task 1 [Claude]: Monorepo, Docker Compose and health check

**Files:**
- Create: `docker-compose.yml`, `Makefile`, `api/go.mod`, `api/Dockerfile`, `api/cmd/jobbi/main.go`, `api/internal/httpapi/router.go`, `web/` (create-next-app, TypeScript, Tailwind, App Router), `web/next.config.ts`
- Test: `api/internal/httpapi/router_test.go`

**Interfaces:**
- Produces: `httpapi.NewRouter(deps Deps) *gin.Engine`, where `Deps` is a struct that later tasks extend. `GET /api/healthz` returns `{"ok":true}`. Compose services `web:3000`, `api:8080`, `mysql:3306` (db `jobbi`), `mysql-test:3307` (db `jobbi_test`), `chrome:9222` (`chromedp/headless-shell`). `make test-api` starts `mysql-test` and runs `go test ./...` with `JOBBI_TEST_DSN` set.

- [ ] **Step 1: Write the failing test** `TestHealthz`: `GET /api/healthz` returns 200 with body `{"ok":true}`.
- [ ] **Step 2: Run** `cd api && go test ./internal/httpapi -run TestHealthz`. Expected: FAIL (package or function missing).
- [ ] **Step 3: Implement** `NewRouter` with the healthz route. Scaffold `web` with `npx create-next-app@15 web --ts --tailwind --app --eslint --no-src-dir`. In `next.config.ts`, add a rewrite from `/api/:path*` to `${process.env.API_URL ?? "http://localhost:8080"}/api/:path*`.
- [ ] **Step 4: Run** the test (expected: PASS). Then `docker compose up -d` and `curl localhost:3000/api/healthz`. Expected: `{"ok":true}` through the proxy.
- [ ] **Step 5: Commit** `feat: scaffold monorepo with compose, Go API health and Next.js proxy`.

### Task 2 [Oak]: Database schema and migrations

**Files:**
- Create: `api/db/migrations/0001_init.up.sql`, `0001_init.down.sql`, `api/sqlc.yaml`
- Test: `api/internal/store/migrate_test.go`

**Interfaces:**
- Produces these tables (InnoDB, utf8mb4, `id BIGINT UNSIGNED AUTO_INCREMENT`, `created_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3)`):
  - `users(id, email VARCHAR(255) UNIQUE NOT NULL, password_hash VARCHAR(255) NOT NULL, created_at)`
  - `sessions(token_hash CHAR(64) PRIMARY KEY, user_id FK, expires_at DATETIME(3) NOT NULL, created_at)`
  - `profiles(id, user_id FK, version INT NOT NULL, data JSON NOT NULL, created_at, UNIQUE(user_id, version))`
  - `honesty_rules(user_id PK FK, data JSON NOT NULL, updated_at DATETIME(3))`
  - `jobs(id, user_id FK, company VARCHAR(255), title VARCHAR(255), description MEDIUMTEXT, analysis JSON, created_at)`
  - `tailorings(id, user_id FK, job_id FK, profile_version INT, intensity ENUM('strict','balanced','stretch'), resume JSON, fit JSON, coverage JSON, violations JSON, pdf MEDIUMBLOB, pages INT, created_at)`
  - No column anywhere holds an API key.
- Produces: `store.Migrate(dsn string) error`, which runs golang-migrate from `db/migrations`.

- [ ] **Step 1: Write the failing test** `TestMigrateUpDown`: against `JOBBI_TEST_DSN`, `Migrate` creates all six tables (query `information_schema.tables`); running down, then up again, succeeds. Also `TestNoKeyColumns`: no column name in the schema matches `(?i)key|token` except `sessions.token_hash`.
- [ ] **Step 2: Run** `make test-api`. Expected: FAIL.
- [ ] **Step 3: Write the SQL migrations** and `store.Migrate` using `github.com/golang-migrate/migrate/v4` with the `file://` source.
- [ ] **Step 4: Run** `make test-api`. Expected: PASS.
- [ ] **Step 5: Commit** `feat(db): initial schema and migrations`.

### Task 3 [Oak]: User-scoped store with sqlc

**Files:**
- Create: `api/db/queries/{users,sessions,profiles,rules,jobs,tailorings}.sql`, generated `api/internal/db/gen/*`, `api/internal/store/store.go`
- Test: `api/internal/store/store_test.go`

**Interfaces:**
- Consumes: schema from Task 2; `profile.Profile` and `profile.HonestyRules` from Task 4. Write Task 4 first if working out of order.
- Produces `store.Store` with:
  - `CreateUser(ctx, email, passwordHash string) (int64, error)`, `UserByEmail(ctx, email) (User, error)`
  - `CreateSession(ctx, userID int64, tokenHash string, expires time.Time) error`, `SessionUser(ctx, tokenHash string, now time.Time) (int64, error)`, `DeleteSession(ctx, tokenHash) error`
  - `SaveProfile(ctx, userID int64, p profile.Profile) (version int, err error)` (version = latest+1), `LatestProfile(ctx, userID) (version int, p profile.Profile, err error)`
  - `SaveRules(ctx, userID, r profile.HonestyRules) error`, `Rules(ctx, userID) (profile.HonestyRules, error)` (zero value when none)
  - `CreateJob(ctx, userID int64, j Job) (int64, error)`, `CreateTailoring(ctx, userID int64, t Tailoring) (int64, error)`, `ListTailorings(ctx, userID int64) ([]TailoringSummary, error)` (newest first), `GetTailoring(ctx, userID, id int64) (Tailoring, error)`
  - `store.ErrNotFound` for missing or other-user rows.

- [ ] **Step 1: Write the failing tests:**
  - `TestProfileVersions`: saving twice gives versions 1 and 2; `LatestProfile` returns version 2 with equal data.
  - `TestUserIsolation` (Review Focus 5): user B's `GetTailoring` on user A's id returns `ErrNotFound`; `ListTailorings(B)` is empty; `LatestProfile(B)` returns `ErrNotFound`.
  - `TestSessionExpiry`: `SessionUser` with `now` after `expires_at` returns `ErrNotFound`.
- [ ] **Step 2: Run** `make test-api`. Expected: FAIL.
- [ ] **Step 3: Write the sqlc queries** with `user_id = ?` in every WHERE clause. Run `make sqlc`. Implement the `Store` methods, marshalling JSON columns with `encoding/json`.
- [ ] **Step 4: Run** `make test-api`. Expected: PASS.
- [ ] **Step 5: Commit** `feat(store): user-scoped data access`.

### Task 4 [Claude]: Profile and honesty-rule types

**Files:**
- Create: `api/internal/profile/profile.go`, `api/internal/profile/validate.go`, `api/testdata/profile_example.json`
- Test: `api/internal/profile/profile_test.go`

**Interfaces:**
- Produces:
  - `Profile{Contact Contact; Headline, Summary string; Skills []SkillGroup; Experience []Experience; Projects []Project; Education []Education; Additional []string; FactBank []string}`
  - `Contact{FullName, Location, Phone, Email, LinkedIn, Portfolio string}`
  - `SkillGroup{Name string; Items []string}`
  - `Experience{Company, Title, Location, Start, End string; Bullets []string}`
  - `Project{Name string; Stack []string; Bullets []string}`
  - `Education{Degree, School, Location, End, GPA string; Notes []string}`
  - `HonestyRules{BannedPhrases []string; SkillConfidence map[string]Confidence; ContextFacts []string; Synonyms []Synonym; PageLimit int}`
  - `Confidence` is one of `"production" | "used" | "familiar"`
  - `Synonym{JobTerm, ProfileSkill string}`
  - `func (p Profile) AllSkills() []string`, `func (p Profile) Validate() error` (requires FullName, at least one Experience or Project, Start set on each Experience)
  - JSON tags are camelCase.
- The fixture is a fictional frontend developer, "Mai Chanthara", with 2 jobs, 1 project and a fact bank, shaped like `resume/master_resume.md`.

- [ ] **Step 1: Write the failing tests:**
  - `TestFixtureRoundTrip`: loading the fixture, then marshalling and unmarshalling, gives an equal value.
  - `TestValidate`: a missing FullName returns an error.
  - `TestAllSkills`: returns the flattened skill items.
- [ ] **Step 2: Run** `go test ./internal/profile`. Expected: FAIL.
- [ ] **Step 3: Implement** the types and the fixture.
- [ ] **Step 4: Run** the tests. Expected: PASS.
- [ ] **Step 5: Commit** `feat(profile): profile and honesty rule types with fixture`.

### Task 5 [Oak]: Login, sessions and the create-user command

**Files:**
- Create: `api/internal/auth/auth.go`, `api/internal/httpapi/auth_handlers.go`, `api/cmd/jobbi-admin/main.go`
- Test: `api/internal/auth/auth_test.go`, `api/internal/httpapi/auth_handlers_test.go`

**Interfaces:**
- Consumes: the session and user methods of `store.Store`.
- Produces:
  - `auth.HashPassword(pw string) (string, error)` and `auth.CheckPassword(hash, pw string) bool` (bcrypt, cost 12)
  - `auth.NewToken() (token, tokenHash string)`: 32 random bytes; base64url token; SHA-256 hex hash stored
  - Middleware `auth.Require(st *store.Store) gin.HandlerFunc`, which sets `userID` in the context and returns 401 `{"error":{"code":"unauthorized"}}` otherwise
  - Cookie `jobbi_session`: HttpOnly, SameSite=Lax, 30-day expiry, Secure when `JOBBI_COOKIE_SECURE=1`
  - Routes: `POST /api/auth/login {email,password}` → 204 plus cookie, or 401 `invalid_credentials`; `POST /api/auth/logout` → 204; `GET /api/me` → `{"email":...}`
  - CLI: `jobbi-admin create-user --email X` reads the password from stdin.

- [ ] **Step 1: Write the failing tests:**
  - `TestPasswordRoundTrip`
  - `TestLoginSetsCookie`: the right password gives 204 and a `jobbi_session` cookie; the wrong one gives 401.
  - `TestMeRequiresSession`: with no cookie, 401; after login, 200 with the email.
  - `TestLogoutClearsSession`: after logout, `/api/me` gives 401.
- [ ] **Step 2: Run** `make test-api`. Expected: FAIL.
- [ ] **Step 3: Implement** auth, the handlers and the CLI.
- [ ] **Step 4: Run** `make test-api`. Expected: PASS. Then run `docker compose exec api jobbi-admin create-user --email <yours>` and log in with curl.
- [ ] **Step 5: Commit** `feat(auth): password login with server-side sessions`.

### Task 6 [Oak]: Profile and rules endpoints, error JSON, key-safe logging

**Files:**
- Create: `api/internal/httpapi/errors.go`, `api/internal/httpapi/logging.go`, `api/internal/httpapi/profile_handlers.go`
- Test: `api/internal/httpapi/profile_handlers_test.go`, `api/internal/httpapi/logging_test.go`

**Interfaces:**
- Produces:
  - `httpapi.WriteError(c *gin.Context, status int, code, message string)`, which writes the body `{"error":{"code","message"}}`.
  - Request logger middleware that logs method, path, status and duration only, never headers or bodies.
  - `GET /api/profile` → `{"version":n,"profile":Profile}`, or 404 `no_profile`.
  - `PUT /api/profile` with a `Profile` body runs `Validate()` (400 `invalid_profile` with the message) and returns `{"version":n}`.
  - `GET /api/honesty-rules` → `HonestyRules`; `PUT /api/honesty-rules` → 204.

- [ ] **Step 1: Write the failing tests:**
  - `TestPutGetProfile`: PUT the fixture, then GET returns version 1 and equal data.
  - `TestPutInvalidProfile`: returns 400 `invalid_profile`.
  - `TestLoggerNeverPrintsKey` (Review Focus 3): send a request with `X-AI-Key: sk-test-SECRET123`; the captured log output does not contain `SECRET123`.
- [ ] **Step 2: Run** `make test-api`. Expected: FAIL.
- [ ] **Step 3: Implement** the handlers and the middleware. Register them behind `auth.Require`.
- [ ] **Step 4: Run** `make test-api`. Expected: PASS.
- [ ] **Step 5: Commit** `feat(api): profile and honesty rules endpoints`.

### Task 7 [Claude]: AI provider interface, fake provider and Gemini

**Files:**
- Create: `api/internal/ai/provider.go`, `api/internal/ai/fake.go`, `api/internal/ai/gemini.go`, `api/internal/ai/prompts.go`
- Test: `api/internal/ai/gemini_test.go` (uses an `httptest` server through the SDK's base-URL option), `api/internal/ai/fake_test.go`

**Interfaces:**
- Consumes: `profile.*` from Task 4; `ats.JobAnalysis` from Task 8. These types are declared in `ats`; write Task 8's types first.
- Produces the interface `ai.Provider`:
  - `Analyze(ctx context.Context, key, jobDescription string) (ats.JobAnalysis, error)`
  - `Fit(ctx context.Context, key string, a ats.JobAnalysis, p profile.Profile, r profile.HonestyRules) (FitVerdict, error)`
  - `Tailor(ctx context.Context, key string, req TailorRequest) (TailorDraft, error)`
- Produces the types:
  - `FitVerdict{Level string ("strong"|"good"|"stretch"|"long_shot"); Reason string; Met, Partial, Missing []string; RequiredMet, RequiredTotal int}`
  - `TailorRequest{Profile profile.Profile; Rules profile.HonestyRules; Analysis ats.JobAnalysis; Intensity string; Feedback []string}`. `Feedback` carries guardrail violations on a retry.
  - `TailorDraft{Resume profile.Profile; Synonyms []profile.Synonym}`
- Errors: `ai.ErrInvalidKey`, `ai.ErrQuota`, `ai.ErrBadResponse`.
- `ai.NewGemini(model string) Provider` uses model `gemini-2.5-flash`, JSON response mode with a response schema per call, a 60 s timeout per call, and retries once on malformed JSON or timeout.
- `ai.Fake` returns fixed, configurable values for tests.
- Prompts (`prompts.go`) state the intensity rules from spec §7.2 verbatim and the rule "use only facts present in the profile JSON; never add skills, numbers, titles, companies or dates".

- [ ] **Step 1: Write the failing tests:**
  - `TestGeminiInvalidKey`: the fake server returns 400 `API_KEY_INVALID`; the result is `errors.Is(err, ErrInvalidKey)`.
  - `TestGeminiQuota`: the server returns 429; the result is `ErrQuota`.
  - `TestGeminiMalformedThenOK`: the first response is non-JSON text and the second is valid; `Analyze` succeeds with 2 calls made.
  - `TestGeminiMalformedTwice` (Review Focus 2): the result is `ErrBadResponse`.
  - `TestErrorsNeverContainKey`: no error string contains the key.
- [ ] **Step 2: Run** `go test ./internal/ai`. Expected: FAIL.
- [ ] **Step 3: Implement** the provider, the fake, the Gemini client and the prompts.
- [ ] **Step 4: Run** the tests. Expected: PASS.
- [ ] **Step 5: Commit** `feat(ai): provider interface with Gemini and fake implementations`.

### Task 8 [Claude]: Keyword normalization and coverage

**Files:**
- Create: `api/internal/ats/ats.go`
- Test: `api/internal/ats/ats_test.go`

**Interfaces:**
- Produces:
  - `JobAnalysis{Required, NiceToHave []string; Requirements []Requirement}` and `Requirement{Text string; Required bool}`
  - `Normalize(term string) string`: lowercases and removes spaces, `.`, `-`, `/` and `_`.
  - `Coverage(a JobAnalysis, pdfText string) CoverageResult`, where `CoverageResult{Matched, Missing []string; Total int}` and keywords keep the job's original spelling.
  - `Vocabulary(p profile.Profile, a JobAnalysis, common []string) []string`
  - `CommonTerms() []string` loads the embedded `ats/common_terms.txt` (about 300 common tech/IT skill terms, MIT-compatible).

- [ ] **Step 1: Write the failing tests:**
  - `TestNormalize` (Review Focus 4): "Node.js", "NodeJS" and "node js" all give "nodejs"; "CI/CD" gives "cicd".
  - `TestCoverage`: with the VML example (required HTML, CSS, Git, PostgreSQL, NodeJS, C#, PHP; nice React, CI/CD) and a pdfText containing "Node.js", "HTML5" and "PostgreSQL", NodeJS is matched and "HTML" matches "HTML5" by token prefix; C#, PHP and CI/CD are missing.
  - `TestCoverageWholeWord`: "Go" is not matched inside "Google".
- [ ] **Step 2: Run** `go test ./internal/ats`. Expected: FAIL.
- [ ] **Step 3: Implement.** Matching normalizes both sides, then checks for a whole-token match against normalized tokens of `pdfText`. A keyword counts as matched if a token equals it or equals it plus trailing digits (HTML ↔ HTML5).
- [ ] **Step 4: Run** the tests. Expected: PASS.
- [ ] **Step 5: Commit** `feat(ats): keyword normalization and coverage`.

### Task 9 [Claude]: Honesty guardrail and tailoring service

**Files:**
- Create: `api/internal/tailor/guardrail.go`, `api/internal/tailor/service.go`
- Test: `api/internal/tailor/guardrail_test.go`, `api/internal/tailor/service_test.go`

**Interfaces:**
- Consumes: `ai.Provider`, `ats.*`, `profile.*`, and `pdf.Renderer`, `pdf.Text` and `pdf.Pages` from Task 10. Write against the Task 10 interfaces; tests use fakes.
- Produces:
  - `Violation{Section, Line, Reason string}`
  - `Check(draft, source profile.Profile, rules profile.HonestyRules, vocab []string) []Violation`. This implements spec §7.3 exactly:
    - any vocabulary term in the draft text that is not in the source's skills or approved synonyms is reported;
    - any number in the draft that does not appear in the source text is reported;
    - experience titles, companies and dates must equal the source's;
    - banned phrases are reported, matched case-insensitively;
    - "familiar" skills may appear only in Skills groups.
  - `Service{AI ai.Provider; PDF pdf.Renderer; Text pdf.TextFunc; Pages pdf.PagesFunc}`
  - `(s Service) Run(ctx, in RunInput) (RunResult, error)`, where `RunInput{Key, JobDescription, Intensity string; Profile profile.Profile; Rules profile.HonestyRules}` and `RunResult{Analysis ats.JobAnalysis; Fit ai.FitVerdict; Resume profile.Profile; Synonyms []profile.Synonym; Violations []Violation; Coverage ats.CoverageResult; PDF []byte; Pages int}`.
  - Flow: Analyze → Fit → Tailor → Check. If there are violations, Tailor once more with `Feedback`, then Check again. Then Render → Text → Coverage → Pages.
  - `ErrJobTooLong` when `len(JobDescription) > 20000` (Review Focus 1); `ErrBadIntensity`.

- [ ] **Step 1: Write the failing tests:**
  - `TestCheckFlagsNewSkill`: the draft adds "Kubernetes", which is not in the source, giving 1 violation.
  - `TestCheckAllowsSynonym`: "RESTful APIs" with the synonym rule {RESTful APIs → REST APIs} passes.
  - `TestCheckFlagsNewNumber`: "300+ orders" when the source has "200+" gives 1 violation.
  - `TestCheckBannedPhrase`: "Full-Stack Developer" with the banned "full-stack" gives 1 violation.
  - `TestCheckTitleChanged`: changing "Founder & Web Developer" to "Technical Lead" gives 1 violation.
  - `TestRunRetriesOnViolation`: the fake AI's first draft violates and the second is clean; the result has 0 violations and Tailor was called twice.
  - `TestRunKeepsViolations`: both drafts violate; the result returns the violations and no error.
  - `TestRunJobTooLong`: 20,001 characters gives `ErrJobTooLong`.
- [ ] **Step 2: Run** `go test ./internal/tailor`. Expected: FAIL.
- [ ] **Step 3: Implement** `Check` and `Run`.
- [ ] **Step 4: Run** the tests. Expected: PASS.
- [ ] **Step 5: Commit** `feat(tailor): honesty guardrail and tailoring orchestration`.

### Task 10 [Claude]: PDF rendering and reading

**Files:**
- Create: `api/internal/pdf/template.html` (port of the one-page A4 layout), `api/internal/pdf/render.go`, `api/internal/pdf/read.go`
- Test: `api/internal/pdf/pdf_test.go` (integration; needs the `chrome` compose service and poppler)

**Interfaces:**
- Produces:
  - `Renderer` interface: `Render(ctx, r profile.Profile) ([]byte, error)`
  - `NewChromeRenderer(wsURL string) Renderer`, which connects with `chromedp.NewRemoteAllocator` to `ws://chrome:9222`.
  - `type TextFunc func([]byte) (string, error)` with `Text` implemented via `pdftotext -layout - -`.
  - `type PagesFunc func([]byte) (int, error)` with `Pages` implemented via `pdfinfo -`.
  - `FileName(r profile.Profile) string` returns `"<FullName> - Resume.pdf"`.
- The template wraps every hyphenated token in `<span class="nw">`. `PrintToPDF` uses A4 with no header or footer.

- [ ] **Step 1: Write the failing tests:**
  - `TestRenderReadsInOrder`: render the fixture. `Text()` contains the full name before "SUMMARY", "SUMMARY" before "EXPERIENCE", and each experience title before its first bullet.
  - `TestHyphenNotMerged`: a fixture bullet with "end-to-end" and the portfolio "mai-chanthara.example" both appear intact in `Text()`.
  - `TestFixtureIsOnePage`: `Pages()` returns 1.
  - `TestFileName`: returns "Mai Chanthara - Resume.pdf".
- [ ] **Step 2: Run** `make test-api`. Expected: FAIL.
- [ ] **Step 3: Implement.** Use `html/template` with a `nw` func that wraps hyphenated words.
- [ ] **Step 4: Run** `make test-api`. Expected: PASS.
- [ ] **Step 5: Commit** `feat(pdf): ATS-safe resume rendering and text extraction`.

### Task 11 [Oak]: Tailoring endpoints

**Files:**
- Create: `api/internal/httpapi/tailoring_handlers.go`
- Modify: `api/cmd/jobbi/main.go` (wire `tailor.Service`, `ai.NewGemini`, the Chrome renderer)
- Test: `api/internal/httpapi/tailoring_handlers_test.go` (uses `ai.Fake` and a fake renderer)

**Interfaces:**
- Consumes: `tailor.Service.Run`, `store.*`, `pdf.FileName`.
- Produces:
  - `POST /api/tailorings` with body `{company,title,jobDescription,intensity}` and header `X-AI-Key`.
    - A missing key gives 400 `ai_key_missing`.
    - `ErrInvalidKey` gives 400 `ai_key_invalid`, `ErrQuota` gives 429 `ai_quota`, `ErrBadResponse` gives 502 `ai_bad_response`, `ErrJobTooLong` gives 400 `job_too_long`, and no profile gives 409 `no_profile`.
    - Success gives 201 `{id, resume, fit, coverage, violations, pages, synonyms}` and saves the job and the tailoring.
  - `GET /api/tailorings` → `[{id, company, title, intensity, fitLevel, matched, total, createdAt}]`
  - `GET /api/tailorings/:id` → the full record without the PDF bytes.
  - `GET /api/tailorings/:id/pdf` → `application/pdf` with `Content-Disposition: attachment; filename="<FileName>"`. It returns 409 `has_violations` when violations are not empty.

- [ ] **Step 1: Write the failing tests:**
  - `TestCreateTailoring`: with a fake AI, the response is 201 and the list returns 1 item with `fitLevel` "good".
  - `TestCreateNoKey`: returns 400 `ai_key_missing`.
  - `TestCreateBadKey`: the fake returns `ErrInvalidKey`, giving 400 `ai_key_invalid`, and nothing is saved (the list is empty).
  - `TestPdfBlockedOnViolations`: returns 409.
  - `TestPdfFilename`: the header equals `attachment; filename="Mai Chanthara - Resume.pdf"`.
  - `TestOtherUserTailoring404`.
- [ ] **Step 2: Run** `make test-api`. Expected: FAIL.
- [ ] **Step 3: Implement** the handlers and wire `main.go`.
- [ ] **Step 4: Run** `make test-api`. Expected: PASS.
- [ ] **Step 5: Commit** `feat(api): tailoring endpoints`.

### Task 12 [Claude]: Web foundation (tokens, login, shell, API client, key storage)

**Files:**
- Create: `web/app/globals.css`, `web/app/login/page.tsx`, `web/app/(app)/layout.tsx`, `web/components/TopBar.tsx`, `web/components/KeyChip.tsx`, `web/components/NextButton.tsx`, `web/lib/api.ts`, `web/lib/aiKey.ts`
- Test: `web/lib/aiKey.test.ts`, `web/lib/api.test.ts`, `web/components/NextButton.test.tsx`

**Interfaces:**
- Produces:
  - `aiKey.get(): string | null`, `aiKey.set(k: string)`, `aiKey.clear()` (localStorage key `jobbi.aiKey`, try/catch around every access)
  - `api.login`, `api.me`, `api.getProfile`, `api.putProfile`, `api.createTailoring(body)`, `api.listTailorings`, `api.getTailoring(id)`, `api.pdfUrl(id)`
  - Each call sends `X-AI-Key` only on `createTailoring` and throws `ApiError{status, code, message}`.
  - CSS custom properties exactly as in DESIGN.md/`mockups/theme.css` (ground, card, ink, action, and the rest), Nunito Sans through `next/font/google`.
  - The `(app)` layout redirects to `/login` when `api.me` returns 401.

- [ ] **Step 1: Write the failing tests:**
  - `aiKey` survives set/get, and `get` returns null when localStorage throws.
  - `api.createTailoring` sends the header `X-AI-Key` and other calls do not.
  - `ApiError` exposes `code` from the JSON body.
  - `NextButton` renders with the class carrying the action colour and is `disabled` when its prop says so.
- [ ] **Step 2: Run** `cd web && npx vitest run`. Expected: FAIL.
- [ ] **Step 3: Implement** to match the mockup top bar and login card styling.
- [ ] **Step 4: Run** `npx vitest run`. Expected: PASS.
- [ ] **Step 5: Commit** `feat(web): tokens, login, app shell and API client`.

### Task 13 [Claude]: Profile page (import master profile JSON)

**Files:**
- Create: `web/app/(app)/profile/page.tsx`
- Test: `web/app/(app)/profile/page.test.tsx`

**Interfaces:**
- Consumes: `api.getProfile`, `api.putProfile`, the honesty-rules calls.
- Produces: a page with two JSON textareas (Profile, Honesty rules), Save, the current version number and server validation messages. This is the stopgap until Plan 2's check-up wizard. It also holds the Gemini key input ("Your key stays in this browser"), which saves through `aiKey.set`.

- [ ] **Step 1: Write the failing tests:**
  - Invalid JSON shows "That isn't valid JSON" and does not call the API.
  - A 400 `invalid_profile` shows the server message.
  - A successful save shows "Saved as version 2".
- [ ] **Step 2: Run** `npx vitest run`. Expected: FAIL.
- [ ] **Step 3: Implement.**
- [ ] **Step 4: Run** the tests. Expected: PASS.
- [ ] **Step 5: Commit** `feat(web): profile import page`.

### Task 14 [Claude]: Tailor page

**Files:**
- Create: `web/app/(app)/tailor/page.tsx`, `web/components/IntensityControl.tsx`, `web/components/VerdictCard.tsx`, `web/components/AtsCard.tsx`, `web/components/ResumePreview.tsx`
- Test: `web/app/(app)/tailor/page.test.tsx`

**Interfaces:**
- Consumes: `api.createTailoring`, `api.pdfUrl`, `aiKey.get`.
- Produces: the layout from `mockups/tailor.html`.
  - Job form: company, title, description, intensity (Balanced by default), and a "Tailor my resume" next button.
  - Thinking state.
  - Result: the resume preview (Arial sheet, never themed), the verdict card, and the ATS card ("The ATS will find {matched} of {total} keywords", missing and matched chips, "Treated X as Y" lines for synonyms).
  - States:
    - violations: Download disabled, with the flag listing each violation line and reason;
    - `long_shot`: Download becomes secondary and "Try a different job" is the next step;
    - `ai_key_invalid` / `ai_key_missing`: the inline key bar with a field and "Save key";
    - `job_too_long`: "That's over 20,000 characters. Paste just the job description."
  - Phone: Job / Resume / Check tabs below 820px.

- [ ] **Step 1: Write the failing tests** (mocking `api`):
  - A good result shows "Good match" and "The ATS will find 14 of 18 keywords", and Download is the only element with the next-step class.
  - A `long_shot` result: Download lacks the next-step class and "Try a different job" has it.
  - A result with violations has Download disabled and shows the violation reason.
  - `ApiError` `ai_key_invalid` shows the key bar.
  - With no key stored, submitting shows the key bar without calling the API.
- [ ] **Step 2: Run** `npx vitest run`. Expected: FAIL.
- [ ] **Step 3: Implement**, reusing the CSS from the mockup as Tailwind classes and tokens.
- [ ] **Step 4: Run** the tests. Expected: PASS.
- [ ] **Step 5: Commit** `feat(web): tailor page`.

### Task 15 [Claude]: History page and end-to-end test

**Files:**
- Create: `web/app/(app)/history/page.tsx`, `web/e2e/tailor.spec.ts`, `docker-compose.e2e.yml` (sets `JOBBI_AI=fake` so `main.go` uses `ai.Fake`)
- Modify: `api/cmd/jobbi/main.go` (honour `JOBBI_AI=fake`)
- Test: `web/app/(app)/history/page.test.tsx`, `web/e2e/tailor.spec.ts`

**Interfaces:**
- Consumes: `api.listTailorings`, `api.pdfUrl`.
- Produces: the list from `mockups/history.html` (company, role, verdict badge, matched/total, intensity, date, download), the empty state "No tailored resumes yet", and phone row cards below 820px.

- [ ] **Step 1: Write the failing tests:**
  - History renders 2 rows newest first, and the empty list shows the empty state.
  - The e2e test: log in as the seeded test user, import the fixture profile on /profile, save the key "test-key", tailor with the VML job text, see "Good match", click Download PDF and receive a PDF named "Mai Chanthara - Resume.pdf", then open /history and see VML.
- [ ] **Step 2: Run** `npx vitest run` and `make e2e`. Expected: FAIL.
- [ ] **Step 3: Implement** the page, the fake-AI switch and the e2e compose file.
- [ ] **Step 4: Run** both. Expected: PASS.
- [ ] **Step 5: Commit** `feat(web): history page and end-to-end tailoring test`.
