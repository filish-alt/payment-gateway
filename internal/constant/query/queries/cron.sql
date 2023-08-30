-- name: CreateCron :exec
INSERT INTO cron_locks (name)
VALUES ($1)
ON CONFLICT (name)
    DO NOTHING;

-- name: LockCron :one
UPDATE cron_locks
SET locked     = true,
    updated_at = now()
WHERE name = $1
  AND locked = false
RETURNING locked;

-- name: UnlockCron :exec
UPDATE cron_locks
SET locked     = false,
    updated_at = now()
WHERE name = $1
  AND locked = true;