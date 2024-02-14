-- name: AddConfig :one
INSERT INTO configs (max_payout, min_payout, tax, vat, service_fee,custom_service_fee)
VALUES ($1, $2, $3, $4, $5,$6)
RETURNING
    id,
    version,
    created_at,
    updated_at,
    max_payout,
    min_payout,
    tax,
    vat,
    service_fee,
    custom_service_fee,
    status;

-- name: UpdateConfig :exec
UPDATE configs
SET deleted_at = now(), status = 'INACTIVE'
WHERE version =$1;

-- name: GetConfig :one
select  * from configs where status = 'ACTIVE';

-- name: GetConfigByVersion :one
select  * from configs where version = $1;