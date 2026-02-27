-- name: CreateContent :one
INSERT INTO contents(
    title,
    code,
    type,
    source_channel_id,
    message_id
) VALUES(
    @title,
    @code,
    @type::content_type,
    @source_channel_id,
    @message_id
) RETURNING *;

-- name: GetContentById :one
SELECT * FROM contents
WHERE id = $1;

-- name: SearchContentByTitle :many
SELECT id, title
FROM contents
WHERE title LIKE CONCAT('%', @title, '%');

-- name: GetContentByCode :one
SELECT * FROM contents
WHERE code = $1;

-- name: UpdateContent :one
UPDATE contents
SET
    title = @title,
    code = @code,
    type = @type,
    source_channel_id = @source_channel_id,
    message_id = @message_id
WHERE id = @id
RETURNING *;

-- name: ListContents :many
SELECT * FROM contents
ORDER BY id
LIMIT @limit_val OFFSET @offset_val;

-- name: ListContentsByType :many
SELECT * FROM contents
WHERE type = @type::content_type
ORDER BY title ASC
LIMIT @limit_val OFFSET @offset_val;

-- name: DeleteContent :exec
DELETE FROM contents
WHERE id = $1;

-- name: InsertEpisodeToContent :one
INSERT INTO episodes(
    content_id,
    episode_number,
    message_id
) VALUES(
    @content_id,
    @episode_number,
    @message_id
) RETURNING *;

-- name: GetEpisodeById :one
SELECT * FROM episodes
WHERE id = $1;

-- name: UpdateEpisode :one
UPDATE episodes
SET
    content_id = @content_id,
    episode_number = @episode_number,
    message_id = @message_id
WHERE id = @id
RETURNING *;

-- name: DeleteEpisode :exec
DELETE FROM episodes
WHERE id = $1;
