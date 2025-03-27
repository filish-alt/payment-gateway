-- name: CreateActivityLog :one
INSERT INTO activity_logs (
        user_id,
        action,
        request_object,
        response_object,
        url,
        ip_address
    )
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;