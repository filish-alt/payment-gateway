-- name: CreateActivityLog :one
INSERT INTO activity_logs (
    id,
    merchant_id,
    domain,
    user_id,
    action,
    request_object,
    response_object,
    url,
    ip_address,
    user_agent,
    browser,
    os,
    device_type,
    device_model,
    app_version,
    os_version,
    created_at,
    updated_at
)
VALUES (
    uuid_generate_v4(),
    $1,
    $2,
    $3,
    $4,
    $5,
    $6,
    $7,
    $8,
    $9,    -- user_agent (string)
    $10,   -- browser (string)
    $11,   -- os (string)
    $12,   -- device_type (string)
    $13,   -- device_model (string)
    $14,   -- app_version (string)
    $15,   -- os_version (string)
    now(),
    now()
)
RETURNING *;
-- name: UpdateActivityLog :one
UPDATE activity_logs a SET 
  merchant_id  = COALESCE(sqlc.narg('merchant_id'), merchant_id),
  domain       = COALESCE(sqlc.narg('domain'), domain),
  user_id      = COALESCE(sqlc.narg('user_id'), user_id),
  action       = COALESCE(sqlc.narg('action'), action),
  request_object  = COALESCE(sqlc.narg('request_object'), request_object),
  response_object = COALESCE(sqlc.narg('response_object'), response_object),
  url          = COALESCE(sqlc.narg('url'), url),
  ip_address   = COALESCE(sqlc.narg('ip_address'), ip_address),
  user_agent   = COALESCE(sqlc.narg('user_agent'), user_agent),
  browser      = COALESCE(sqlc.narg('browser'), browser),
  os           = COALESCE(sqlc.narg('os'), os),
  device_type  = COALESCE(sqlc.narg('device_type'), device_type),
  device_model = COALESCE(sqlc.narg('device_model'), device_model),
  app_version  = COALESCE(sqlc.narg('app_version'), app_version),
  os_version   = COALESCE(sqlc.narg('os_version'), os_version),
  updated_at   = now()
WHERE id = $1
RETURNING *;