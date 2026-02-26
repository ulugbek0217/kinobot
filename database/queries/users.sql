-- name: CreateUser :one
INSERT INTO users(
  telegram_id,
  username,
  first_name,
  is_vip,
  vip_expires_at
) VALUES (
  sqlc.arg('telegram_id'),
  sqlc.arg('username'),
  sqlc.arg('first_name'),
  sqlc.arg('is_vip'),
  sqlc.narg('vip_expires_at')
) RETURNING *;

-- name: GetUserById :one
SELECT * FROM users
WHERE id = $1;

-- name: GetUserByTelegramId :one
SELECT * FROM users
WHERE telegram_id = $1;

-- name: MakeUserVip :one
UPDATE users
SET is_vip = true, vip_expires_at = $2
WHERE id = $1
RETURNING *;

-- name: ListUsers :many
SELECT * FROM users
ORDER BY id
LIMIT $1 OFFSET $2;

-- name: DeleteUser :exec
DELETE FROM users
WHERE id = $1;
