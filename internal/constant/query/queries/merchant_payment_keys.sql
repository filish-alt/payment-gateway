-- name: CreateMerchantPaymentKey :one
INSERT INTO "merchant_payment_keys" (token_id, merchant_id, client_id, payment_method_id) 
VALUES($1, $2, $3, $4) 
RETURNING *;

-- name: GetMerchantPaymentKeyByMerchantPaymentID :one
SELECT mk.id,
    mk.token_id,
    mk.client_id,
    mk.payment_method_id,
    mk.status,
    mk.created_at,
    mk.updated_at,
    m.id AS merchant_id,
    m.name AS merchant_name,
    m.status AS merchant_status,
    m.email AS merchant_email,
    m.phone_number AS merchant_phone_number,
    m.address AS merchant_address,
    m.merchant_name AS merchant_merchant_name,
    m.payment_method_list AS payment_method_list,
    m.logo AS merchant_logo,
    m.recurring AS merchant_recurring,
    m.return_url AS merchant_return_url,
    m.callback_url AS merchant_callback_url,
    m.service_fee AS merchant_service_fee,
    m.created_at AS merchant_created_at,
    m.updated_at AS merchant_updated_at,
    m.wallet_id AS merchant_wallet_id
FROM merchant_payment_keys mk
JOIN merchants m ON m.id = mk.merchant_id
WHERE mk.merchant_id = $1 
    AND mk.payment_method_id = $2
    AND m.deleted_at IS NULL 
    AND mk.deleted_at IS NULL 
    AND mk.status = 'ACTIVE';

-- name: InActiveMerchantPaymentkey :exec
UPDATE merchant_payment_keys 
SET status = 'INACTIVE'
WHERE merchant_id = $1 
    AND payment_method_id = $2
  AND deleted_at IS NULL 
  AND status = 'ACTIVE';
