
-- name: CreatePaymentLink :one
INSERT INTO payment_links (
    code,
    merchant_id, 
    title,
    link_url,
    description,
    expires_at, 
    currency_id,
    customer_phone,
    customer_name,
    customer_email,
    max_usage, 
    total_amount,
    payment_method_list,
    is_product_based,
    wallet_id
    )
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)
RETURNING *;

-- name: GetPaymentLinkByID :one
WITH product_prices AS (
    SELECT 
        p.id as product_id,
        json_agg(
            json_build_object(
                'id', pr.id,
                'name', pr.name,
                'description', pr.description,
                'amount', pr.amount,
                'expiration', pr.expiration,
                'frequency', pr.frequency,
                'frequency_interval', pr.frequency_interval,
                'status', pr.status,
                'recurring_cycle', pr.recurring_cycle,
                'grace_period', pr.grace_period,
                'immediate_cancel_require', pr.immediate_cancel_require,
                'surcharge_merchant', pr.surcharge_merchant,
                'service_id', pr.service_id,
                'extra', pr.extra,
                'created_at', pr.created_at,
                'updated_at', pr.updated_at,
                'currency', json_build_object(
                    'id', prc.id,
                    'name', prc.name,
                    'code', prc.code,
                    'status', prc.status,
                    'created_at', prc.created_at,
                    'updated_at', prc.updated_at
                )
            )
        ) FILTER (WHERE pr.id IS NOT NULL) as prices
    FROM products p
    LEFT JOIN prices pr ON p.id = pr.product_id AND pr.deleted_at IS NULL
    LEFT JOIN currencies prc ON pr.currency_id = prc.id
    GROUP BY p.id
)
SELECT 
    pl.id, 
    pl.merchant_id, 
    pl.title, 
    pl.description, 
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
    pl.is_product_based,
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
        'updated_at', w.updated_at,
        'status', w.status
    ) AS wallet,
    COALESCE(
        json_agg(
            json_build_object(
                'product_id', p.id,
                'name', p.name,
                'description', p.description,
                'amount', p.amount,
                'picture_url', p.picture_url,
                'status', p.status,
                'type', p.type,
                'upgrade_policy', p.upgrade_policy,
                'branch_id', p.branch_id,
                'created_at', p.created_at,
                'updated_at', p.updated_at,
                'merchant_quantity', plp.merchant_quantity,
                'allow_customer_qty', plp.allow_customer_quantity,
                'min_quantity', plp.min_quantity,
                'max_quantity', plp.max_quantity,
                'prices', COALESCE(pp.prices, '[]')
            )
        ) FILTER (WHERE p.id IS NOT NULL), '[]'
    )::json AS products
FROM payment_links pl
JOIN merchants m ON pl.merchant_id = m.id
JOIN currencies c ON pl.currency_id = c.id
LEFT JOIN wallets w ON pl.wallet_id = w.id
LEFT JOIN payment_link_products plp ON pl.id = plp.payment_link_id AND plp.deleted_at IS NULL
LEFT JOIN products p ON plp.product_id = p.id AND p.deleted_at IS NULL
LEFT JOIN product_prices pp ON p.id = pp.product_id
WHERE pl.id = $1 AND pl.merchant_id = $2 AND pl.deleted_at IS NULL
GROUP BY pl.id, m.id, c.id, w.id;


-- name: GetPaymentLinkByShortCode :one
WITH product_prices AS (
    SELECT 
        p.id as product_id,
        json_agg(
            json_build_object(
                'id', pr.id,
                'name', pr.name,
                'description', pr.description,
                'amount', pr.amount,
                'expiration', pr.expiration,
                'frequency', pr.frequency,
                'frequency_interval', pr.frequency_interval,
                'status', pr.status,
                'recurring_cycle', pr.recurring_cycle,
                'grace_period', pr.grace_period,
                'immediate_cancel_require', pr.immediate_cancel_require,
                'surcharge_merchant', pr.surcharge_merchant,
                'service_id', pr.service_id,
                'extra', pr.extra,
                'created_at', pr.created_at,
                'updated_at', pr.updated_at,
                'currency', json_build_object(
                    'id', prc.id,
                    'name', prc.name,
                    'code', prc.code,
                    'status', prc.status,
                    'created_at', prc.created_at,
                    'updated_at', prc.updated_at
                )
            )
        ) FILTER (WHERE pr.id IS NOT NULL) as prices
    FROM products p
    LEFT JOIN prices pr ON p.id = pr.product_id AND pr.deleted_at IS NULL
    LEFT JOIN currencies prc ON pr.currency_id = prc.id
    GROUP BY p.id
)
SELECT 
    pl.id,  
    pl.merchant_id, 
    pl.title, 
    pl.description, 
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
    pl.is_product_based,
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
        'updated_at', w.updated_at,
        'status', w.status
    ) AS wallet,
    COALESCE(
        json_agg(
            json_build_object(
                'product_id', p.id,
                'name', p.name,
                'description', p.description,
                'amount', p.amount,
                'picture_url', p.picture_url,
                'status', p.status,
                'type', p.type,
                'upgrade_policy', p.upgrade_policy,
                'branch_id', p.branch_id,
                'created_at', p.created_at,
                'updated_at', p.updated_at,
                'merchant_quantity', plp.merchant_quantity,
                'allow_customer_qty', plp.allow_customer_quantity,
                'min_quantity', plp.min_quantity,
                'max_quantity', plp.max_quantity,
                'prices', COALESCE(pp.prices, '[]')
            )
        ) FILTER (WHERE p.id IS NOT NULL), '[]'
    )::json AS products
FROM payment_links pl
JOIN merchants m ON pl.merchant_id = m.id
JOIN currencies c ON pl.currency_id = c.id
LEFT JOIN wallets w ON pl.wallet_id = w.id
LEFT JOIN payment_link_products plp ON pl.id = plp.payment_link_id AND plp.deleted_at IS NULL
LEFT JOIN products p ON plp.product_id = p.id AND p.deleted_at IS NULL
LEFT JOIN product_prices pp ON p.id = pp.product_id
WHERE pl.code = $1 AND pl.deleted_at IS NULL
GROUP BY pl.id, m.id, c.id, w.id;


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

-- name: CountSuccessfulPaymentsByPaymentLink :one
SELECT COUNT(*) AS successful_count
FROM payment_intents
WHERE payment_link_id = sqlc.arg('payment_link_id')
  AND status = 'SUCCEEDED'
  AND deleted_at IS NULL;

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

