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
    @telegram_id,
    @name,
    @url,
    @sort,
    @invitable,
    @mandatory,
    @is_default
) RETURNING *;

-- name: UpdateChannel :one
UPDATE channels
SET
    name = @name,
    url = @url,
    sort = @sort,
    invitable = @invitable,
    mandatory = @mandatory,
    is_default = @is_default
WHERE id = @id
RETURNING *;

-- name: GetChannelById :one
SELECT * FROM channels
WHERE id = $1;

-- name: ListChannels :many
SELECT * FROM channels
ORDER BY id
LIMIT @limit_val OFFSET @offset_val;

-- name: DeleteChannel :exec
DELETE FROM channels
WHERE id = $1;
