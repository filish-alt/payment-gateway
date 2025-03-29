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
    now(),
    now()
)
RETURNING *;
-- name: UpdateActivityLog :one
UPDATE activity_logs a SET 
  merchant_id     = COALESCE(sqlc.narg('merchant_id'), merchant_id),
  domain          = COALESCE(sqlc.narg('domain'), domain),
  user_id         = COALESCE(sqlc.narg('user_id'), user_id),
  action          = COALESCE(sqlc.narg('action'), action),
  request_object  = COALESCE(sqlc.narg('request_object'), request_object),
  response_object = COALESCE(sqlc.narg('response_object'), response_object),
  url             = COALESCE(sqlc.narg('url'), url),
  ip_address      = COALESCE(sqlc.narg('ip_address'), ip_address),
  updated_at      = now()
WHERE id = $1
RETURNING
  a.id,
  a.merchant_id,
  a.domain,
  a.user_id,
  a.action,
  a.request_object,
  a.response_object,
  a.url,
  a.ip_address,
  a.created_at;
