-- name: CreateContentChannel :one
INSERT INTO content_channels(
    content_id,
    channel_id,
    sort
) VALUES(
    @content_id,
    @channel_id,
    @sort
) RETURNING *;

-- name: UpdateContentChannelSort :one
UPDATE content_channels
SET sort = @sort
WHERE id = @id
RETURNING *;

-- name: GetContentChannelById :one
SELECT * FROM content_channels
WHERE id = $1;

-- name: ListContentChannelsByContentId :many
SELECT * FROM content_channels
WHERE content_id = $1
ORDER BY sort;

-- name: DeleteContentChannel :exec
DELETE FROM content_channels
WHERE id = $1;
