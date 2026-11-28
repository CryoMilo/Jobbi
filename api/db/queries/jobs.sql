-- name: CreateJob :execlastid
INSERT INTO jobs (user_id, company, title, description, analysis) VALUES (?, ?, ?, ?, ?);
