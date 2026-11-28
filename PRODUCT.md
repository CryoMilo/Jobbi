# Product

<!-- impeccable:product-schema 1 -->

## Platform

web

## Stack

Next.js (TypeScript, Tailwind CSS) frontend + Go REST API + MySQL, run locally with Docker Compose. Chosen by Oak as a learning goal (see `docs/superpowers/specs/2026-11-28-jobbi-v1-design.md`). Oak hand-writes the Go handlers and database layer; Claude writes setup, Docker, AI prompt wiring and the remaining code.

## Users

- **v1:** Oak, a Bangkok-based React/Tailwind frontend developer applying broadly to IT jobs, who currently tailors each resume by hand.
- **Later:** job seekers in general, many of them without spare money, applying to English-language job postings and wanting a resume that passes ATS screening without lying.

Their job: paste a job description, get a resume that passes the ATS and holds up in the interview, download it, and apply manually.

## Product Purpose

Jobbi tailors a user's resume to a specific job description for ATS screening, using only facts the user has confirmed are true. Success for v1: Oak uses Jobbi for their own job applications instead of tailoring by hand. Being mentioned in reels is a bonus.

## Positioning

The resume tailor that won't lie for you. Competitors (Jobscan, Teal, Rezi, Kickresume) optimize keywords and generate AI bullets; Jobbi adds a check-up interview that catches inflated claims, an honest fit verdict that tells users when a job is a long shot, and a deterministic guardrail that blocks any skill, number or title the user didn't confirm. Free, open source, bring-your-own AI key.

## Operating Context

- First run: upload an existing resume (PDF/DOCX), answer AI-generated stepped questions (target roles, reality check of claims, page length, missing info), get a master profile plus honesty rules.
- Each application: paste an English job description, pick intensity (Strict / Balanced / Stretch), review the fit verdict and ATS check panel (extracted text, keyword coverage), edit lines if needed, download a one-page PDF.
- History: tailored resumes saved per company and job.
- The user's AI key (Gemini first) stays in their browser.

## Capabilities and Constraints

- Job descriptions are English only; resumes are output in English.
- Every intensity level is truthful; no fabrication mode exists or will exist. Gaps are shown in the app, never annotated on the resume.
- Output is ATS-safe: single column, real text, standard headings, no tables/icons/images in the resume.
- Multi-user data model from day one, though v1 has one account.
- Never: auto-apply, LinkedIn scraping.
- Undecided: license (AGPL suggested vs MIT); final vision, mission, tagline and social handle.

## Brand Commitments

- Name: **Jobbi**.
- An **original chibi, anthropomorphic mascot** (not based on any existing character) that guides the check-up and reacts to results (idle, thinking, happy, worried).
- **Mascot-driven seasonal themes** are planned: the mascot and accent colors change with seasons or events. The theming system must make mascot art and accent palettes swappable.
- The build is vlogged publicly; the app doubles as Oak's portfolio piece.
- Draft taglines (not final): "Tailored to the job. True to you." / "ATS-ready. Interview-proof."

## Evidence on Hand

- A real worked example: Oak's original resume, its ATS-safe master version and a VML-tailored version in `resume/` (private; must not be committed to the public repo).
- No users, testimonials, metrics or press yet. Do not fabricate any.
- No mascot art exists yet.

## Product Principles

1. Truth is the ceiling, ATS performance is the goal: push as hard as the facts allow, never past them.
2. Tell users the honest verdict, even when it's "skip this job".
3. The user stays in control: they confirm facts, review every resume, and apply themselves.
4. Free and inspectable: open source, the user's key, the user's data.
