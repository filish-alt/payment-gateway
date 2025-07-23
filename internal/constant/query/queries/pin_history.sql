-- name: AddPinToHistory :exec
  INSERT INTO user_pin_history (user_sso_id, pin_hash) 
  VALUES ($1, $2)
  RETURNING user_sso_id;


-- name: CleanUpOldPinHistory :exec
DELETE FROM user_pin_history
WHERE id NOT IN (
    SELECT id
    FROM user_pin_history
    WHERE user_pin_history.user_sso_id = $1
    ORDER BY user_pin_history.created_at DESC 
    LIMIT $2
)
AND user_sso_id = $1;

-- name: GetPinHistory :many
SELECT pin_hash, created_at
FROM user_pin_history 
WHERE user_sso_id = $1 
ORDER BY created_at DESC;

-- name: GetPinHistoryCount :one
SELECT COUNT(*) as count
FROM user_pin_history 
WHERE user_sso_id = $1;

