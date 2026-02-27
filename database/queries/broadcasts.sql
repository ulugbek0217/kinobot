-- name: CreateBroadcast :one
INSERT INTO broadcasts(
    type,
    from_chat_id,
    message_id,
    success_count,
    fail_count,
    status,
    scheduled_at,
    sent_at
) VALUES(
    @type::broadcast_type,
    @from_chat_id,
    @message_id,
    @success_count,
    @fail_count,
    @status::broadcast_status,
    @scheduled_at,
    @sent_at
) RETURNING *;

-- name: UpdateBroadCast :exec
UPDATE broadcasts
SET
    success_count = @success_count,
    fail_count = @fail_count,
    status = @status::broadcast_status,
    scheduled_at = @scheduled_at,
    sent_at = @sent_at
WHERE id = @id;

-- name: ListBroadcasts :many
SELECT * FROM broadcasts
ORDER BY id
LIMIT @limit_val OFFSET @offset_val;

-- name: ListBroadCastsByStatus :many
SELECT * FROM broadcasts
WHERE status = @status::broadcast_status
ORDER BY id
LIMIT @limit_val OFFSET @offset_val;
