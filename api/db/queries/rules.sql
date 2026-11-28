-- name: UpsertRules :exec
INSERT INTO honesty_rules (user_id, data) VALUES (?, ?)
ON DUPLICATE KEY UPDATE data = VALUES(data);

-- name: GetRules :one
SELECT data FROM honesty_rules WHERE user_id = ?;
