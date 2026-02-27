-- name: CreateMemberLog :one
INSERT INTO member_logs(
    user_id,
    channel_id,
    subscribed
) VALUES(
    @user_id,
    @channel_id,
    @subscribed
) RETURNING *;

-- name: UpdateMemberLog :one
UPDATE member_logs
SET subscribed = $1
RETURNING *;

-- name: GetMemberLog :one
SELECT * FROM member_logs
WHERE user_id = @user_id AND channel_id = @channel_id;
