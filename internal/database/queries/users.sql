-- name: CreateUser :one
INSERT INTO users(
  telegram_id,
  username,
  first_name,
  is_vip,
  vip_expires_at
) VALUES (
  $1, $2, $3, $4, $5
) RETURNING *;
