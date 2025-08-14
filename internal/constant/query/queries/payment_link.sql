
-- name: CreatePaymentLink :one
INSERT INTO payment_links (
    code,
    merchant_id, 
    title,
    link_url,
    description,
    expires_at, 
    amount,
    currency_id,
    customer_phone,
    customer_name,
    customer_email,
    status,
    max_usage, 
    total_amount,
    payment_method_list,
    is_product_based,
    wallet_id
    )
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17)
RETURNING *;

-- name: GetPaymentLinkByID :one
SELECT 
    pl.id, 
    pl.merchant_id, 
    pl.title, 
    pl.description, 
    pl.amount, 
    pl.currency_id, 
    pl.customer_phone, 
    pl.customer_name, 
    pl.customer_email, 
    pl.link_url,
    pl.code, 
    pl.expires_at, 
    pl.status, 
    pl.payment_method_list, 
    pl.wallet_id,
    pl.created_at, 
    pl.updated_at, 
    pl.deleted_at,
    pl.max_usage,
    pl.total_amount,
    json_build_object(
        'id', m.id, 
        'name', m.name, 
        'email', m.email, 
        'phone_number', m.phone_number,
        'merchant_name', m.merchant_name,
        'callback_url', m.callback_url,
        'return_url', m.return_url,
        'status', m.status
    ) AS merchant,
    json_build_object(
        'id', c.id,
        'name', c.name,
        'code', c.code,
        'status', c.status
    ) AS currency,
    json_build_object(
        'id', w.id,
        'merchant_id', w.merchant_id,
        'type', w.type,
        'wallet_id', w.wallet_id,
        'name', w.name,
        'description', w.description,
        'created_at', w.created_at,
        'updated_at', w.updated_at
    ) AS wallet
FROM payment_links pl
JOIN merchants m ON pl.merchant_id = m.id
JOIN currencies c ON pl.currency_id = c.id
LEFT JOIN wallets w ON pl.wallet_id = w.id
WHERE pl.id = $1 AND pl.merchant_id = $2 AND pl.deleted_at IS NULL;


-- name: GetPaymentLinkByShortCode :one
SELECT 
    pl.id,  
    pl.merchant_id, 
    pl.title, 
    pl.description, 
    pl.amount, 
    pl.currency_id, 
    pl.customer_phone, 
    pl.customer_name, 
    pl.customer_email, 
    pl.link_url, 
    pl.code, 
    pl.expires_at, 
    pl.status, 
    pl.payment_method_list, 
    pl.wallet_id,
    pl.created_at, 
    pl.updated_at, 
    pl.deleted_at,
    pl.max_usage,
    pl.total_amount,
    json_build_object(
        'id', m.id, 
        'name', m.name, 
        'email', m.email, 
        'phone_number', m.phone_number,
        'merchant_name', m.merchant_name,
        'callback_url', m.callback_url,
        'return_url', m.return_url,
        'status', m.status
    ) AS merchant,
    json_build_object(
        'id', c.id,
        'name', c.name,
        'code', c.code,
        'status', c.status
    ) AS currency,
    json_build_object(
        'id', w.id,
        'merchant_id', w.merchant_id,
        'type', w.type,
        'wallet_id', w.wallet_id,
        'name', w.name,
        'description', w.description,
        'created_at', w.created_at,
        'updated_at', w.updated_at
    ) AS wallet
FROM payment_links pl
JOIN merchants m ON pl.merchant_id = m.id
JOIN currencies c ON pl.currency_id = c.id
LEFT JOIN wallets w ON pl.wallet_id = w.id
WHERE pl.code = $1 AND pl.deleted_at IS NULL;


-- name: GetPaymentLinksByMerchant :many
SELECT 
    pl.id, 
    pl.merchant_id, 
    pl.title, 
    pl.description, 
    pl.amount, 
    pl.currency_id, 
    pl.customer_phone, 
    pl.customer_name, 
    pl.customer_email, 
    pl.link_url, 
    pl.code, 
    pl.expires_at, 
    pl.status, 
    pl.payment_method_list, 
    pl.wallet_id,
    pl.created_at, 
    pl.updated_at, 
    pl.deleted_at,
    pl.max_usage,
    pl.total_amount
FROM payment_links pl
WHERE pl.merchant_id = $1 AND pl.deleted_at IS NULL
ORDER BY pl.created_at DESC
LIMIT $2 OFFSET $3;

-- name: UpdatePaymentLink :one
UPDATE payment_links 
SET 
    title = COALESCE(sqlc.narg('title'), title),
    description = COALESCE(sqlc.narg('description'), description),
    status = COALESCE(sqlc.narg('status'), status),
    expires_at = COALESCE(sqlc.narg('expires_at'), expires_at),
    max_usage = COALESCE(sqlc.narg('max_usage'), max_usage),
    updated_at = now()
WHERE id = sqlc.arg('id')
 And merchant_id= sqlc.arg('merchant_id') AND deleted_at IS NULL
RETURNING *;


-- name: DeletePaymentLink :exec
UPDATE payment_links 
SET 
    deleted_at = now(),
    updated_at = now()
WHERE id = $1 And merchant_id=$2 AND deleted_at IS NULL;

-- name: CheckShortCodeExists :one
SELECT EXISTS(
    SELECT 1 FROM payment_links 
    WHERE code = $1 AND deleted_at IS NULL
);

-- name: CountPaymentLinksByMerchant :one
SELECT COUNT(*) FROM payment_links 
WHERE merchant_id = $1 AND deleted_at IS NULL;