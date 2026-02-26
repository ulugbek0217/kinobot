-- name: CreateContent :one
INSERT INTO contents(
    title,
    code,
    type,
    source_channel_id,
    message_id
) VALUES(
    sqlc.arg('title'),
    sqlc.arg('code'),
    sqlc.arg('type'),
    sqlc.arg('source_channel_id'),
    sqlc.arg('message_id')
) RETURNING *;

-- name: GetContentById :one
SELECT * FROM contents
WHERE id = $1;

-- name: GetContentByCode :one
SELECT * FROM contents
WHERE code = $1;

-- name: UpdateContent :one
UPDATE contents
SET
    title = sqlc.arg('title'),
    code = sqlc.arg('code'),
    type = sqlc.arg('type'),
    source_channel_id = sqlc.arg('source_channel_id'),
    message_id = sqlc.arg('message_id')
WHERE id = sqlc.arg('id')
RETURNING *;

-- name: ListContents :many
SELECT * FROM contents
ORDER BY id
LIMIT $1 OFFSET $2;

-- name: DeleteContent :exec
DELETE FROM contents
WHERE id = $1;

-- name: InsertEpisodeToContent :one
INSERT INTO episodes(
    content_id,
    episode_number,
    message_id
) VALUES(
    sqlc.arg('content_id'),
    sqlc.arg('episode_number'),
    sqlc.arg('message_id')
) RETURNING *;

-- name: GetEpisodeById :one
SELECT * FROM episodes
WHERE id = $1;

-- name: UpdateEpisode :one
UPDATE episodes
SET
    content_id = sqlc.arg('content_id'),
    episode_number = sqlc.arg('episode_number'),
    message_id = sql.arg('message_id')
WHERE id = sqlc.arg('id')
RETURNING *;

-- name: DeleteEpisode :exec
DELETE FROM episodes
WHERE id = $1;
