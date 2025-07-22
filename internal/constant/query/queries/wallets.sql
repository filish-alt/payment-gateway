-- name: CreateWallet :one
INSERT INTO wallets(merchant_id, type, wallet_id, name, description)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: GetWalletByID :one
SELECT 
    wallets.*,
     COALESCE(json_agg(
            json_build_object(
                'id', payment_methods.id,
                'label', payment_methods.label,
                'name', payment_methods.name,
                'logo', payment_methods.logo,
                'status', payment_methods.status,
                'web_support', payment_methods.web_support,
                'bill_support', payment_methods.bill_support,
                'recurring_support', payment_methods.recurring_support,
                'payout_support', payment_methods.payout_support,
                'require_payment_initiation', payment_methods.require_payment_initiation,
                'require_account', payment_methods.require_account,
                'created_at', payment_methods.created_at,
                'updated_at', payment_methods.updated_at
            )
        )filter (where payment_methods.id is not null),'[]')::json AS payment_methods,
     COALESCE(json_agg(
            json_build_object(
        'id', qr_codes.id,
        'wallet_id', qr_codes.wallet_id,
        'amount', qr_codes.amount, 
        'type', qr_codes.type,
        'name', qr_codes.name,
        'description', qr_codes.description,
        'created_at', qr_codes.created_at,
        'updated_at', qr_codes.updated_at,
        'expires_at', qr_codes.expires_at
    ))filter (where qr_codes.id is not null) , '[]')::json AS qr_codes
FROM wallets
LEFT JOIN wallet_payment_channels ON wallets.id = wallet_payment_channels.wallet_id
LEFT JOIN payment_methods ON payment_methods.id = wallet_payment_channels.payment_channel_id
LEFT JOIN qr_codes ON qr_codes.wallet_id = wallets.id AND qr_codes.deleted_at IS NULL
WHERE wallets.merchant_id = COALESCE(sqlc.narg('merchant_id'),wallets.merchant_id)
AND wallets.id = $1
AND wallets.deleted_at IS NULL
GROUP BY wallets.id;

-- name: UpdateWallet :one
UPDATE wallets
SET
    status = COALESCE(sqlc.narg('status'), status),
    name = COALESCE(sqlc.narg('name'), name),
    description = COALESCE(sqlc.narg('description'), description),
    updated_at = now()
WHERE
    id = $1
    AND deleted_at IS NULL
    and merchant_id = $2
RETURNING *;

-- name: GetPrimaryWalletByMerchantID :one
SELECT 
    wallets.*,
 COALESCE(json_agg(
            json_build_object(
                'id', payment_methods.id,
                'label', payment_methods.label,
                'name', payment_methods.name,
                'logo', payment_methods.logo,
                'status', payment_methods.status,
                'web_support', payment_methods.web_support,
                'bill_support', payment_methods.bill_support,
                'recurring_support', payment_methods.recurring_support,
                'payout_support', payment_methods.payout_support,
                'require_payment_initiation', payment_methods.require_payment_initiation,
                'require_account', payment_methods.require_account,
                'created_at', payment_methods.created_at,
                'updated_at', payment_methods.updated_at
            )
        )filter (where payment_methods.id is not null),'[]')::json AS payment_methods,
COALESCE(json_agg(
            json_build_object(
        'id', qr_codes.id,
        'wallet_id', qr_codes.wallet_id,
        'amount', qr_codes.amount, 
        'type', qr_codes.type,
        'name', qr_codes.name,
        'description', qr_codes.description,
        'created_at', qr_codes.created_at,
        'updated_at', qr_codes.updated_at,
        'expires_at', qr_codes.expires_at
    ))filter (where qr_codes.id is not null),'[]')::json AS qr_codes
FROM wallets
LEFT JOIN wallet_payment_channels ON wallets.id = wallet_payment_channels.wallet_id
LEFT JOIN payment_methods ON payment_methods.id = wallet_payment_channels.payment_channel_id
LEFT JOIN qr_codes ON qr_codes.wallet_id = wallets.id AND qr_codes.deleted_at IS NULL
WHERE wallets.merchant_id = $1
  AND wallets.type = 'MAIN'
  AND wallets.deleted_at IS NULL
GROUP BY wallets.id;

-- name: RemoveWalletPaymentChannels :exec
UPdate wallet_payment_channels 
set deleted_at=now()
WHERE wallet_id = $1 and deleted_at IS NULL
RETURNING id;

-- name: DeleteWallet :one
Update wallets set deleted_at=now() where merchant_id=$1 and id=$2 and deleted_at is NULL and type!='MAIN' RETURNING *;

-- name: InsertWalletPaymentChannels :exec
INSERT INTO wallet_payment_channels (wallet_id, payment_channel_id)
SELECT $1, unnest(@payment_channels::uuid[])
ON CONFLICT (wallet_id, payment_channel_id) WHERE deleted_at IS NULL DO NOTHING;

-- name: InsertQRMetaData :one
INSERT INTO qr_codes 
(wallet_id, amount, type, expires_at, name, description)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: GetQRMetaData :one
SELECT 
qr.*,
  json_build_object(
    'id', w.id,
    'merchant_id', w.merchant_id,
    'type', w.type, 
    'wallet_id', w.wallet_id, 
    'name', w.name,
    'description', w.description,
    'created_at', w.created_at,
    'updated_at', w.updated_at,
    'status', w.status,
    'merchant', json_build_object(
      'id', m.id, 
			'name', m.name, 
			'phone_number', m.phone_number, 
			'email', m.email, 
			'status', m.status, 
			'address', m.address, 
			'merchant_name', m.merchant_name, 
			'license_document', m.license_document, 
			'license_number', m.license_number, 
			'tin_number', m.tin_number, 
			'secret', m.secret, 
			'logo', m.logo, 
			'recurring', m.recurring, 
			'detail', m.detail, 
			'return_url', m.return_url, 
			'callback_url', m.callback_url, 
			'created_at',m.created_at,
			'updated_at',m.updated_at,
      'payment_method_list',m.payment_method_list
    ),
    'payment_channels', COALESCE(
      json_agg(
        json_build_object(
          'id', pm.id,
          'label', pm.label,
          'name', pm.name,
          'logo', pm.logo,
          'status', pm.status,
          'web_support', pm.web_support,
          'bill_support', pm.bill_support,
          'recurring_support', pm.recurring_support,
          'payout_support', pm.payout_support,
          'require_payment_initiation', pm.require_payment_initiation,
          'require_account', pm.require_account,
          'created_at', pm.created_at,
          'updated_at', pm.updated_at
        ) 
        ORDER BY pm.created_at
      ) FILTER (WHERE pm.id IS NOT NULL),
      '[]'::json
    )
  ) AS wallet 
FROM qr_codes qr
JOIN wallets w ON qr.wallet_id = w.id
JOIN merchants m ON w.merchant_id = m.id
LEFT JOIN wallet_payment_channels wpc ON w.id = wpc.wallet_id
LEFT JOIN payment_methods pm ON wpc.payment_channel_id = pm.id
WHERE 
  qr.id = $1 
  AND qr.deleted_at IS NULL 
  AND w.deleted_at IS NULL
  AND m.deleted_at is NULL
GROUP BY 
  qr.id, 
  w.id, 
  m.id;

-- name: DeleteQrCode :one
UPDATE qr_codes 
SET deleted_at = NOW() 
WHERE qr_codes.id = $1
AND qr_codes.deleted_at IS NULL
AND wallet_id IN (
  SELECT id FROM wallets w
  WHERE w.merchant_id = $2 
  AND w.deleted_at IS NULL
)
RETURNING qr_codes.*;

-- name: UpdateQRCode :one
UPDATE qr_codes 
SET 
    amount = COALESCE(sqlc.narg('amount'), amount),
    status = COALESCE(sqlc.narg('status'), status),
    expires_at = COALESCE(sqlc.narg('expires_at'), expires_at),
    name = COALESCE(sqlc.narg('name'), name),
    description = COALESCE(sqlc.narg('description'), description),
    updated_at = now()
WHERE 
    qr_codes.id = $1
    AND qr_codes.deleted_at IS NULL
    AND qr_codes.wallet_id IN (
        SELECT w.id FROM wallets w
        WHERE w.merchant_id = $2 
        AND w.deleted_at IS NULL
    )
RETURNING *;

-- name: InsertQRCodePaymentChannels :exec
INSERT INTO qr_code_payment_channels (qr_code_id, payment_channel_id)
SELECT $1, unnest(@payment_channels::uuid[])
ON CONFLICT (qr_code_id, payment_channel_id) WHERE deleted_at IS NULL DO NOTHING;

-- name: RemoveQRCodePaymentChannels :exec
UPDATE qr_code_payment_channels 
SET deleted_at = now()
WHERE qr_code_id = $1 AND deleted_at IS NULL
RETURNING id;

-- name: GetQRCodePaymentChannels :many
SELECT 
    pm.*
FROM qr_code_payment_channels qpc
JOIN payment_methods pm ON qpc.payment_channel_id = pm.id
WHERE qpc.qr_code_id = $1 
    AND qpc.deleted_at IS NULL
    AND pm.deleted_at IS NULL
ORDER BY pm.created_at;

-- name: RemoveQRCodeProducts :exec
UPDATE qr_code_products 
SET deleted_at = now()
WHERE qr_code_id = $1 AND deleted_at IS NULL
RETURNING id;

-- name: GetQRCodeProducts :many
SELECT 
    p.*
FROM qr_code_products qcp
JOIN products p ON qcp.product_id = p.id
WHERE qcp.qr_code_id = $1 
    AND qcp.deleted_at IS NULL
    AND p.deleted_at IS NULL
ORDER BY p.created_at;

-- name: InsertQRCodeProducts :exec
INSERT INTO qr_code_products (qr_code_id, product_id)
SELECT $1, unnest(@product_ids::uuid[])
ON CONFLICT (qr_code_id, product_id) WHERE deleted_at IS NULL DO NOTHING;

-- name: CreateQRPaymentToken :one
INSERT INTO qr_payment_tokens (
    qr_code_id, token_hash, jti, expires_at
) VALUES (
    $1, $2, $3, $4
) RETURNING *;

-- name: ValidateQRPaymentToken :one
SELECT * FROM qr_payment_tokens 
WHERE token_hash = $1 
    AND deleted_at IS NULL 
    AND expires_at > now() 
    AND is_used = false;

-- name: MarkQRPaymentTokenAsUsed :one
UPDATE qr_payment_tokens 
SET 
    is_used = true,
    used_at = now(),
    updated_at = now()
WHERE token_hash = $1 
    AND deleted_at IS NULL
RETURNING *;


-- name: CleanupExpiredTokens :exec
UPDATE qr_payment_tokens 
SET 
    deleted_at = now(),
    updated_at = now()
WHERE expires_at < now() - interval '1 hour'
    AND deleted_at IS NULL;


