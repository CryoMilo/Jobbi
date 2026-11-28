-- name: CreateUser :execlastid
INSERT INTO users (email, password_hash) VALUES (?, ?);

-- name: UserByEmail :one
SELECT id, email, password_hash FROM users WHERE email = ?;

-- name: UserByID :one
SELECT id, email, password_hash FROM users WHERE id = ?;
