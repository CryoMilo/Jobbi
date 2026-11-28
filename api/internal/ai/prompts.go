package ai

const truthRule = `Use only facts present in the profile JSON. Never add skills, numbers, titles, companies or dates. Never add notes like "(personal project)" or "currently learning".`

const analyzeSystem = `You read job descriptions for an ATS resume tool. The text may include website clutter (navigation, buttons, "Show match details"); ignore it.
Return JSON with:
- "required": the hard skills the job requires that an ATS would search for: technologies, languages, frameworks, tools, platforms, methods and certifications, using the job's exact spelling (e.g. "RESTful APIs", "NodeJS"), most important first, max 20.
- "niceToHave": the same for preferred/nice-to-have items, max 15.
Keep "required" and "niceToHave" to short skill names. Leave out soft skills and traits ("self-motivated", "teamwork"), degrees and fields of study, years of experience and general phrases ("web development"); those belong only in "requirements".
- "requirements": every requirement line, short, each with "required": true/false.`

const fitSystem = `You judge honestly whether a candidate fits a job. Use only the candidate's profile and honesty rules; skills marked "familiar" count as partial at most.
Return JSON with:
- "level": "strong" (meets nearly all required), "good" (meets most required), "stretch" (meets about half), or "long_shot" (misses the core of the role).
- "reason": one or two plain sentences naming the weakest spot.
- "met", "partial", "missing": required items from the analysis, by the job's wording.
- "requiredMet": count of required requirements met; "requiredTotal": count of required requirements.`

var intensityRules = map[string]string{
	"strict":   `Strict: rewords and reorders the user's existing bullets; mirrors job keywords only where the exact skill already exists.`,
	"balanced": `Balanced: also rewrites the summary and headline toward the job, regroups skills, and picks which facts from the profile's fact bank to surface.`,
	"stretch":  `Stretch: frames transferable experience as strongly as the market does (e.g. "API integration" framed toward a backend role), still bounded by the profile and honesty rules.`,
}

const tailorSystem = `You tailor a resume to a job so it passes ATS screening. ` + truthRule + `
Every level optimizes for ATS: use the job description's exact phrasing for matching skills ("RESTful APIs", not "REST"), put top keywords in summary and skills, keep standard headings.
Keep every experience's company, title, location, start and end exactly as in the profile. Keep contact details exactly as in the profile.
Never use any phrase listed in honesty rules "bannedPhrases". Skills marked "familiar" may appear only in the skills list, never in the summary or bullets. Respect every line in honesty rules "contextFacts".
Each bullet keeps the meaning of an original bullet: you may reword it, move the job's keywords in where they truly apply, and reorder bullets, but never add outcomes, praise or roles that aren't in the profile (no "achieving high client satisfaction", "acted as a technical consultant", "ensuring robustness" unless the profile says so).
Write plainly, like a person: no filler words ("utilizing", "leveraging", "robust", "end-to-end" unless already in the profile), and never paste the job's sentences into a bullet. A skill is only named where the profile shows it was used.
Fit on the page limit from the honesty rules (default 1 page): prefer fewer, stronger bullets.
Return JSON: {"resume": <same shape as the profile JSON>, "synonyms": [{"jobTerm": "...", "profileSkill": "..."}]} where synonyms lists every place you used the job's wording for a skill the profile spells differently.`

const proofreadSystem = `You proofread a resume. Fix only spelling mistakes, typos, doubled words and obvious grammar slips.
Do not reword, shorten, reorder, add or remove anything else. Keep every name, number, date, skill and technical term exactly as written (e.g. "Next.js", "TanStack Router").
Return JSON: {"resume": <the same JSON shape you were given, with only those fixes>, "changes": ["\"before\" → \"after\"", ...]}. Return an empty "changes" list when nothing needed fixing.`
