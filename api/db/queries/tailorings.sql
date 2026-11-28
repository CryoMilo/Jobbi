-- name: CreateTailoring :execlastid
INSERT INTO tailorings (user_id, job_id, profile_version, intensity, resume, fit, coverage, violations, synonyms, pdf, pages)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: ListTailorings :many
SELECT t.id, j.company, j.title, t.intensity, t.fit, t.coverage, t.violations, t.created_at
FROM tailorings t JOIN jobs j ON j.id = t.job_id
WHERE t.user_id = ?
ORDER BY t.created_at DESC, t.id DESC;

-- name: GetTailoring :one
SELECT t.id, t.job_id, j.company, j.title, j.description, j.analysis, t.profile_version, t.intensity,
       t.resume, t.fit, t.coverage, t.violations, t.synonyms, t.pdf, t.pages, t.created_at
FROM tailorings t JOIN jobs j ON j.id = t.job_id
WHERE t.user_id = ? AND t.id = ?;

-- name: UpdateTailoring :execrows
UPDATE tailorings SET resume = ?, coverage = ?, violations = ?, pdf = ?, pages = ?
WHERE user_id = ? AND id = ?;
