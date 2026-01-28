-- name: CreateUser :one
INSERT INTO users (id, created_at, updated_at, name)
VALUES (sqlc.arg(id), sqlc.arg(created_at), sqlc.arg(updated_at), sqlc.arg(name))
RETURNING id, created_at, updated_at, name;
