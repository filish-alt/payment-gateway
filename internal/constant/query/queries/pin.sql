-- name: SetUserPin :exec
UPDATE users 
SET pin_hash = $2, pin_set_at = now(), updated_at = now()
WHERE sso_id = $1;

-- name: GetUserPin :one
SELECT pin_hash, pin_set_at
FROM users 
WHERE sso_id = $1;
