-- name: CreateSessionDevice :exec
INSERT INTO session_devices (jti, user_id, exp, user_agent, device_token, device_name)
VALUES ($1, $2, $3, $4, $5, $6);

-- name: CountActiveSessionsByUserID :one
SELECT COUNT(*)::int FROM session_devices
WHERE user_id = $1 AND revoked = false;

-- name: GetOldestActiveSession :one
SELECT jti::text FROM session_devices
WHERE user_id = $1 AND revoked = false
ORDER BY created_at ASC
LIMIT 1;

-- name: RevokeSessionByJTI :exec
UPDATE session_devices SET revoked = true WHERE jti = $1;

-- name: RevokeAllSessionsByUserID :exec
UPDATE session_devices SET revoked = true WHERE user_id = $1;
