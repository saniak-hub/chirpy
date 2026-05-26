-- name: CreateUser :one
INSERT INTO users (id, created_at, updated_at, email, password, token)
VALUES (
    gen_random_uuid(),
    NOW(),
    NOW(),
    $1,
    $2,
    $3
)
RETURNING *;

-- name: ResetUsers :exec
TRUNCATE TABLE users RESTART IDENTITY CASCADE;

-- name: GetUserByEmail :one
SELECT * FROM users
WHERE email = $1 ;
