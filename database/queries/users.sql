-- name: CreateUser :one
INSERT INTO users(
  telegram_id,
  username,
  first_name,
  is_vip,
  vip_expires_at
) VALUES (
  @telegram_id,
  @username,
  @first_name,
  @is_vip,
  @vip_expires_at
) RETURNING *;

-- name: GetUserById :one
SELECT * FROM users
WHERE id = $1;

-- name: GetUserByTelegramId :one
SELECT * FROM users
WHERE telegram_id = $1;

-- name: MakeUserVip :one
UPDATE users
SET is_vip = true,
    vip_expires_at = @expires_at
WHERE id = @id
RETURNING *;

-- name: ListUsers :many
SELECT * FROM users
ORDER BY id
LIMIT @limit_val OFFSET @offset_val;

-- name: DeleteUser :exec
DELETE FROM users
WHERE id = $1;
