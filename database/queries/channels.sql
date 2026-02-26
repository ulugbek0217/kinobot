-- name: CreateChannel :one
INSERT INTO channels(
    telegram_id,
    name,
    url,
    sort,
    invitable,
    mandatory,
    is_default
) VALUES(
    sqlc.arg('telegram_id'),
    sqlc.arg('name'),
    sqlc.arg('url'),
    sqlc.arg('sort'),
    sqlc.arg('invitable'),
    sqlc.arg('mandatory'),
    sqlc.arg('is_default')
) RETURNING *;

-- name: UpdateChannel :one
UPDATE channels
SET
    name = sqlc.arg('name'),
    url = sqlc.arg('url'),
    sort = sqlc.arg('sort'),
    invitable = sqlc.arg('invitable'),
    mandatory = sqlc.arg('mandatory'),
    is_default = sqlc.arg('is_default')
WHERE id = sqlc.arg('id')
RETURNING *;

-- name: GetChannelById :one
SELECT * FROM channels
WHERE id = $1;

-- name: ListChannels :many
SELECT * FROM channels
ORDER BY id
LIMIT $1 OFFSET $2;
