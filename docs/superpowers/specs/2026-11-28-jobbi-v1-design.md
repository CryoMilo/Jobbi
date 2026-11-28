# Jobbi v1 — Design

Date: 2026-11-28 · Status: draft for Oak's approval

## 1. Intent and why

Jobbi is a web app that tailors a job seeker's resume to a specific job description so it passes ATS screening, using only facts the user has confirmed are true. The user downloads the PDF and applies manually.

Why it exists:
- **Oak's job search.** Oak is applying broadly to IT roles in Bangkok. Hand-tailoring each resume is slow; this session tailored one by hand (VML) and that loop is what Jobbi automates.
- **Learning.** Oak is a React/Tailwind frontend developer who wants real experience with Next.js, Go, MySQL, Docker, hosting, architecture, testing and analytics. Tech choices follow those learning goals, not just speed.
- **Content and portfolio.** Oak will vlog the build, publish it open source, and list it on their resume. It should be something a hiring manager is glad to read the code of.

Positioning: honesty is the selling point, ATS performance is the job. Draft tagline: *"Tailored to the job. True to you."* (brand copy not final; see §10).

## 2. Success

**v1 is done when Oak uses Jobbi for their own job applications** instead of tailoring by hand. Being mentioned in reels is a bonus, not a criterion.

## 3. Goals, non-goals, anti-goals

**v1 goals**
1. Check-up onboarding: upload resume → AI asks generated, stepped questions → confirmed master profile + honesty rules.
2. Tailoring a resume to a pasted job description at three intensity levels.
3. ATS check panel: extracted text + keyword coverage, with one-click adds for keywords the user truly has.
4. Fit verdict per job.
5. One-page (or user-chosen length) ATS-safe PDF download.
6. Saved history of tailored resumes per company/job.
7. Bring-your-own AI key (Gemini first).
8. Public open-source repo from day one.

**Non-goals for v1** (designed not to block them later)
- Public sign-up, hosted public instance, privacy policy, account deletion flow
- Multiple resume templates, cover letters, job tracker, analytics
- Second AI provider (the interface supports it; implementation comes after v1)

**Anti-goals (never)**
- Auto-applying to jobs or scraping LinkedIn.
- Inventing skills, experience, titles, team sizes or metrics the user didn't confirm. This includes any "fake it" mode, public or private.
- Annotating resumes with labels like "(personal project)" or "currently learning". Gaps belong in the app's fit report, not on the resume.

## 4. Constraints

- **Multi-user from the start.** Only Oak uses v1, but the schema and code always scope data by user. No "single global profile" shortcuts.
- **The API key is never stored server-side.** It lives in the user's browser (localStorage) and is sent with each AI-backed request in a header. The Go API uses it in memory for that request only and never writes it to the database, logs or error messages.
- **ATS-safe output.** Single column, real text, standard section headings, no tables/icons/images, links as visible text, no page header/footer, hyphenated tokens kept from wrapping (this session found wrapped hyphens merge in text extraction: `portfolio-de-oak` → `portfolio-deoak`).
- **Public repo, private data.** Oak's real resume (currently `resume/` in this repo) must not be committed to the public repo. Example data in the repo must be fictional.
- **Runs locally with `docker compose up`** in v1.
- **English job descriptions only.** Resumes are output in English. No translation or Thai normalization in v1.
- **Themeable from day one.** Oak plans mascot-driven seasonal themes: all colors come from design tokens with a swappable accent palette, and mascot art is loaded per theme (one folder of state images per theme). v1 ships one default theme. The resume PDF itself is never themed.

## 5. Approaches considered

| | Approach | Trade-off | Decision |
|---|---|---|---|
| **A** | Next.js frontend + Go REST API + MySQL, Docker Compose | Two codebases and more setup before anything shows on screen; Go does the real work (parsing, AI calls, guardrails, ATS checks, PDF, storage) | **Chosen** — Go is a stated learning goal and a real resume gap |
| B | Next.js does nearly everything; small Go service only renders PDFs | Fastest to a working app, but Go becomes token and can't honestly go on the resume | Rejected |
| C | Go renders pages (templ + htmx), no Next.js | Simplest deploy, most Go, but drops Next.js from the learning list | Rejected |

## 6. Architecture

```
Browser ─▶ Next.js (UI: check-up wizard, tailoring, history, mascot)
              │  REST/JSON  (+ X-AI-Key header on AI-backed calls)
              ▼
           Go API ─▶ MySQL
              ├─▶ AI provider interface ─▶ Gemini (v1)
              └─▶ PDF renderer (headless Chrome) + PDF text extractor
```

Monorepo layout (proposed):
```
/web     Next.js app (TypeScript, Tailwind)
/api     Go service
/docs    specs, plans
docker-compose.yml   web, api, mysql, chrome (if the renderer needs its own container)
```

## 7. Features in detail

### 7.1 Check-up onboarding
1. User pastes their Gemini key (a short "get a free key" guide precedes this step).
2. User uploads a resume (PDF or DOCX). The API extracts text and the AI converts it into the **profile schema** (§8.1).
3. The AI generates 4–10 questions specific to this resume. Each step: one question, 2–4 suggested answers, plus "Other" (free text). Categories:
   - **Target roles** (multi-select allowed)
   - **Reality check** of claims that look inflated (titles like "Lead", team sizes, metrics, "full-stack", skills with no supporting experience). Example from Oak: *"Your resume says Founder & Technical Lead. Did you lead other developers?"*
   - **Length**: 1 or 2 pages
   - **Missing info**: e.g. graduation date, vague bullets ("what kind of bugs?")
   - **Leftovers in the document**: e.g. draft notes like "if you have a number — otherwise cut this clause"
4. Answers update the profile and produce **honesty rules** (§8.2).
5. The user reviews the resulting master resume, edits anything inline, and saves. Any answer can be revisited later from a profile page.

Wizard step sketch:
```
Step 3 of 7 · Reality check                 [mascot: curious]
──────────────────────────────────────────
Your resume says "Founder & Technical Lead".
Did you lead other developers?
( ) Yes, I led a team of ___
( ) No, I built it myself
( ) I built it with heavy AI help
( ) Other: ____________
                        [Back]   [Next →]
```

### 7.2 Tailoring
Input: job description (pasted text), company name, job title, intensity.

Intensity levels — all truthful:
- **Strict:** rewords and reorders the user's existing bullets; mirrors job keywords only where the exact skill already exists.
- **Balanced:** also rewrites the summary and headline toward the job, regroups skills, and picks which facts from the profile's fact bank to surface.
- **Stretch:** frames transferable experience as strongly as the market does (e.g. "API integration" framed toward a backend role), still bounded by the profile and honesty rules.

Every level optimizes for ATS: use the job description's exact phrasing for matching skills ("RESTful APIs", not "REST"), put top keywords in summary and skills, standard headings, parse-safe template.

### 7.3 Honesty guardrail (deterministic, in Go)
The AI's output is never trusted on its own. After generation, the API validates the tailored resume against the profile:
- every skill in the output exists in the profile (or in an approved synonym list for the user, e.g. "REST APIs" ↔ "RESTful APIs");
- every number in the output (200+, 12-person, 3, GPA) appears in the profile;
- job titles, companies and dates match the profile exactly;
- no phrase banned by honesty rules appears (e.g. "full-stack" for Oak).

On violation: one automatic retry with the violations fed back to the AI; if it still fails, show the result with the offending lines highlighted and blocked from export until edited.

**How skills are found in free text** *(Claude's call)*: the check uses a known-terms vocabulary = the user's profile skills + the job's extracted keywords + a curated, open-source list of common tech/IT skill terms shipped with the repo. Any vocabulary term found in the output (case-insensitive, whole-word/phrase match after normalization) must map to a profile skill or an approved synonym. Free-text framing that names no unconfirmed skill passes, which is how Stretch works: it differs from Balanced in how aggressively it rewrites the headline, summary and bullet emphasis toward the job using transferable experience, not in which skills it may name.

**Synonyms** *(Claude's call)*: during tailoring, the AI proposes mappings from job keywords to profile skills (e.g. "RESTful APIs" ↔ "REST APIs", "PostgreSQL" ↔ "Postgres"). Proposed mappings are applied immediately and listed in the ATS panel as "Treated X as Y", each with a reject button. Rejecting re-runs the check. Accepted mappings are saved to the user's honesty rules (§8.2) so later tailorings reuse them; the profile page lists them for editing.

**Editing a tailored resume** *(Claude's call)*: the user can edit any line of a tailored resume inline. Every save re-runs the honesty check and the page-length check. Edits stay in that tailoring only; if the edit adds a new fact, the user can press "Add to master profile", which creates a new profile version (§8.3). Nothing flows back automatically.

### 7.4 ATS check panel
After rendering, the API extracts text from the generated PDF and shows:
- the extracted text exactly as an ATS would read it, to confirm reading order;
- keyword coverage: the AI extracts required and nice-to-have keywords from the job description once per job; coverage is computed in Go by matching against the extracted text. Example: *"Matched 14 of 18. Missing: Kubernetes, CI/CD, MySQL, Jenkins."*
- for each missing keyword: if the profile contains it, a one-click "add" that re-tailors with it included; if not, it feeds the fit verdict.

### 7.5 Fit verdict
Per job, four levels: **Strong match / Good match / Stretch / Long shot**, with a one-paragraph reason and lists of matched vs missing requirements (required vs nice-to-have). Example: *"Long shot: Go backend role. You match 3 of 9 core requirements."* Shown before the user spends time on the resume, and stored with the tailoring.

### 7.6 PDF output
- One template in v1: the one-page A4 template from this session (`resume/resume.html`), ported to a Go `html/template` fed from the profile schema.
- Rendered with headless Chrome. Page length is checked after rendering; if it exceeds the user's chosen length, the API asks the AI to shorten (drop lowest-priority bullets, tighten wording) and re-renders, up to 3 attempts, then reports.
- Downloaded file name: `<Full Name> - Resume.pdf` (no job title in the name; recruiters see it).

### 7.7 Saved history
A list of tailorings: company, job title, date, intensity, fit verdict, keyword coverage. Opening one shows the job description, the tailored resume, the ATS panel, and re-download. Users can duplicate a tailoring to try another intensity.

### 7.8 Mascot
An original chibi character (not based on any existing character). v1 needs four states: idle, thinking (during AI calls), happy (strong match), worried (long shot). Placeholder art is fine until real art exists; the UI should make swapping images trivial.

## 8. Data

### 8.1 Profile schema (the master resume)
Structured JSON, versioned. Sections: contact, headline, summary, skills (grouped), experience (company, title, location, start/end, bullets), projects (name, stack, bullets), education, additional, plus a **fact bank** (true details cut for space). Oak's `resume/master_resume.md` is the reference example of the content shape; the "Fact bank" and "Honesty constraints" sections there map to §8.1 and §8.2.

### 8.2 Honesty rules
Per user, produced by the check-up and editable:
- banned phrases (e.g. "full-stack", "Technical Lead");
- skill confidence: production / used / familiar. Only production and used skills may appear in summary or bullets; familiar skills only in the skills list;
- facts with context (e.g. "built with heavy AI assistance") that tailoring must not contradict.
- approved synonyms (job wording ↔ profile skill), built up from the ATS panel (§7.3).

### 8.3 Tables (MySQL)
- `users`
- `profiles` (user_id, version, profile JSON, created_at). Each confirmed edit creates a new version; tailorings reference the version they used.
- `honesty_rules` (user_id, rules JSON, updated_at)
- `jobs` (user_id, company, title, description text, extracted keywords JSON, created_at)
- `tailorings` (user_id, job_id, profile_version, intensity, resume JSON, fit verdict JSON, ATS result JSON, PDF blob or file path, created_at)

No table stores API keys.

## 9. Who builds what

Oak hand-writes the Go handlers and the database layer (schema, migrations, queries); these are their core learning goals. Claude writes the project setup, Docker Compose, Next.js frontend, AI prompt wiring, PDF rendering and the test scaffolding. The plan should order work so Oak's Go/DB tasks are small, teachable steps with a visible result each, and Claude's tasks unblock them.

## 10. Auth, keys, testing

- **Auth (v1):** email + password with server-side sessions, one account (Oak's). Schema is ready for public sign-up later. *(Claude's call — simplest thing that keeps data user-scoped.)*
- **Keys:** see §4. The UI shows clearly that the key stays in the browser.
- **Testing:** Go unit tests for the honesty guardrail, keyword coverage and page-count loop; integration tests run against a fake AI provider with recorded responses; Next.js component tests for the wizard; one end-to-end test of upload → check-up → tailor → download. Tests are part of the learning goal, not an afterthought.

## 11. Open items owned by Oak (not blocking the plan)

- License: AGPL (Claude's suggestion, protects against closed forks) vs MIT (simpler).
- Final vision, mission, tagline and handle. Drafts: *Vision:* every job seeker gets a fair shot at the human on the other side of the ATS. *Mission:* tailor every resume to pass the ATS using only what's true about you.
- Mascot art source (draw, commission, or AI-assisted then refined).

Product context for design work lives in `PRODUCT.md` (written with the impeccable design skill).

## 12. Left to the builder

- Go router (Gin or Echo), DB access (sqlc vs GORM), migration tool, PDF text-extraction library, Chrome driver (chromedp vs Gotenberg container).
- Next.js routing structure and component library; Tailwind for styling (Oak's strength).
- Exact AI prompts and JSON schemas for AI responses.
- File storage for PDFs (DB blob vs volume) in v1.

## 13. Related, separate project

**Content workflow:** using the Notion MCP with Claude to generate episode ideas, storyboards, scripts, and B-roll/screen-capture lists for vlogging the build. To be brainstormed after this design is approved.
