-- name: CreatePaymentIntent :one
INSERT INTO
  "payment_intents" (
    "third_party_payment_id",
    "user_subscription_method_id",
    "payment_type",
    "amount",
    "status",
    "reason_failed",
    "currency_id",
    "callback_url",
    "return_url",
    "branch_id",
    "description",
    "extra",
    "customer_id",
    "split_bill",
    "bill_ref_no",
    "merchant_id",
    "config_version",
    "payment_method_list",
    "provider_cut",
    "wallet_id"
  )
VALUES (
    $1,
    $2,
    $3,
    $4,
    $5,
    $6,
    $7,
    $8,
    $9,
    $10,
    $11,
    $12,
    $13,
    $14,
    $15,
    $16,
    $17,
    $18,
    $19,
    $20
  )
RETURNING *;
-- name: UpdatePaymentIntent :one
UPDATE
  "payment_intents"
SET
  "amount" = COALESCE(sqlc.narg('amount'), amount),
  "reason_failed" = COALESCE(sqlc.narg('reason_failed'), reason_failed),
  "status" = COALESCE(sqlc.narg('status'), status),
  "description" = COALESCE(sqlc.narg('description'), description),
  "extra" = COALESCE(sqlc.narg('extra'), extra),
  "discount_id" = COALESCE(sqlc.narg('discount_id'), discount_id),
  "config_version" = COALESCE(sqlc.narg('config_version'), config_version),
  "provider_cut" = COALESCE(sqlc.narg('provider_cut'), provider_cut),
  "updated_at" = now()
WHERE
  id = $1
  and deleted_at is null RETURNING *;

-- name: GetPaymentIntentDetail :one
SELECT
  p.*,
  json_build_object(
    'id', cu.id,
    'full_name', cu.full_name,
    'phone_number', cu.phone_number,
    'merchant_id', cu.merchant_id,
    'email', cu.email,
    'status', cu.status,
    'created_at', cu.created_at,
    'updated_at', cu.updated_at
  ) AS customer,
  json_build_object(
    'id', c.id,
    'name', c.name,
    'code', c.code,
    'status', c.status,
    'created_at', c.created_at
  ) AS currency,
  json_build_object(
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
			'updated_at',m.updated_at
  ) AS merchant,
  json_build_object(
    'id', w.id,
    'merchant_id', w.merchant_id,
    'type', w.type, 
    'wallet_id', w.wallet_id, 
    'name', w.name,
    'description', w.description,
    'created_at', w.created_at,
    'updated_at', w.updated_at
  ) AS wallet,
 (
  select
    json_agg(
      json_build_object(
        'id',
        spr.id,
        'status',
        spr.status,
        'created_at',
        spr.created_at,
        'updated_at',
        spr.updated_at,
        'payment_intent_id',
        spr.payment_intent_id,
        'split_ratio',
        spr.split_ratio,
        'split_type',
        spr.split_type,
        'merchant_id',
        spr.merchant_id
      ) )
      FROM        split_payment_rules spr
        where spr.payment_intent_id = p.id
   
) AS split_payment_rules
FROM payment_intents p
JOIN customers cu ON p.customer_id = cu.id
JOIN currencies c ON p.currency_id = c.id
JOIN merchants m ON p.merchant_id = m.id
JOIN wallets w ON p.wallet_id = w.id
WHERE p.id = $1
  AND p.merchant_id = COALESCE(sqlc.narg('merchant_id'), p.merchant_id);


-- name: CheckWebDiscountUsage :one
WITH usage_stats AS (
  SELECT 
    COUNT(*) FILTER (WHERE customer_id = @customer_id::uuid) AS customer_count,
    COUNT(*) AS total_count
  FROM payment_intents 
  WHERE discount_id = @discount_id::uuid AND status != 'FAILED'
),
current_amount AS (
  SELECT amount 
  FROM payment_intents 
  WHERE id = @id::uuid
)
SELECT 1
FROM discounts d
CROSS JOIN current_amount ca
WHERE d.id = @discount_id::uuid
  AND d.max_redemption_per_user > COALESCE(
    (SELECT customer_count FROM usage_stats), 0
  )
  AND (
    -- FLAT discount budget check
    (d.discount_type = 'FLAT' AND d.max_budget >= 
      (d.amount * COALESCE((SELECT total_count FROM usage_stats), 0) + d.amount))
    OR 
    -- General redemption limit check
    (d.max_redemption > COALESCE((SELECT total_count FROM usage_stats), 0))
    OR
    -- PERCENT discount budget check
    (d.discount_type = 'PERCENT' AND d.max_budget >= 
      ((ca.amount * d.amount / 100) * 
      (COALESCE((SELECT total_count FROM usage_stats), 0) + 1))
  ));
  
-- name: GetPaymentIntentByThirdParty :one
SELECT 
  "p"."id",
  "p"."discount_id",
  "p"."third_party_payment_id",
  "p"."user_subscription_method_id",
  "p"."payment_type",
  "p"."amount",
  "p"."status",
  "p"."reason_failed",
  "p"."currency_id",
  "p"."callback_url",
  "p"."return_url",
  "p"."branch_id",
  "p"."description",
  "p"."extra",
  "p"."customer_id",
  "p"."split_bill",
  "p"."bill_ref_no",
  "p"."created_at",
  "p"."merchant_id",
  "p"."updated_at",
  "p"."config_version",
  "p"."provider_cut",
  "p"."payment_method_list",
  "cu"."id" AS customer_id,
  "cu"."full_name" AS customer_full_name,
  "cu"."merchant_id" AS merchant_id,
  "cu"."phone_number" AS customer_phone,
  "cu"."email" AS customer_email,
  "cu"."status" AS customer_status,
  "cu"."created_at" AS customer_created_at,
  "cu"."updated_at" AS customer_updated_at,
  json_build_object(
       'id', c.id,
       'name', c.name,
       'code', c.code,
       'created_at',c.created_at,
       'status',c.status
    ) AS currency,
    json_build_object(
      'id',m.id,
      'name',m.name,
      'status',m.status,
      'email',m.email,
      'phone_number',m.phone_number,
      'address',m.address,
      'merchant_name',m.merchant_name,
      'logo',m.logo,
      'payment_method_list',m.payment_method_list,
      'created_at',m.created_at
    ) as merchant
 
FROM payment_intents p
Join customers cu ON p.customer_id=cu.id
JOIN currencies c ON p.currency_id=c.id
Join merchants m ON p.merchant_id=m.id
WHERE p.third_party_payment_id = $1 and p.merchant_id=COALESCE(sqlc.narg('merchant_id'),p.merchant_id);