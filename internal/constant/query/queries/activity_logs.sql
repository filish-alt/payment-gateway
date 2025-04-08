-- name: CreateActivityLog :one
INSERT INTO activity_logs (
    merchant_id,
    domain,
    user_id,
    action,
    request_object,
    response_object,
    url,
    ip_address,
    status,
    error,
    user_agent,
    browser,
    os,
    os_version,
    device_type,
    device_model,
    app_version
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10,
    $11, $12, $13, $14, $15, $16, $17)
RETURNING *;
