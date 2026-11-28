-- name: MaxProfileVersion :one
SELECT CAST(COALESCE(MAX(version), 0) AS SIGNED) FROM profiles WHERE user_id = ?;

-- name: InsertProfile :exec
INSERT INTO profiles (user_id, version, data) VALUES (?, ?, ?);

-- name: LatestProfile :one
SELECT version, data FROM profiles WHERE user_id = ? ORDER BY version DESC LIMIT 1;

-- name: ProfileAt :one
SELECT data FROM profiles WHERE user_id = ? AND version = ?;
