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
    "provider_cut"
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
    $19
  )
RETURNING *;
-- name: UpdatePaymentIntent :one
UPDATE
  "payment_intents"
SET
  "third_party_payment_id" = COALESCE(
    sqlc.narg('third_party_payment_id'),
    third_party_payment_id
  ),
  "user_subscription_method_id" = COALESCE(
    sqlc.narg('user_subscription_method_id'),
    user_subscription_method_id
  ),
  "payment_type" = COALESCE(sqlc.narg('payment_type'), payment_type),
  "amount" = COALESCE(sqlc.narg('amount'), amount),
  "reason_failed" = COALESCE(sqlc.narg('reason_failed'), reason_failed),
  "callback_url" = COALESCE(sqlc.narg('callback_url'), callback_url),
  "return_url" = COALESCE(sqlc.narg('return_url'), return_url),
  "branch_id" = COALESCE(sqlc.narg('branch_id'), branch_id),
  "status" = COALESCE(sqlc.narg('status'), status),
  "currency_id" = COALESCE(sqlc.narg('currency_id'), currency_id),
  "description" = COALESCE(sqlc.narg('description'), description),
  "extra" = COALESCE(sqlc.narg('extra'), extra),
  "customer_id" = COALESCE(sqlc.narg('customer_id'), customer_id),
  "split_bill" = COALESCE(sqlc.narg('split_bill'), split_bill),
  "bill_ref_no" = COALESCE(sqlc.narg('bill_ref_no'), bill_ref_no),
  "discount_id" = COALESCE(sqlc.narg('discount_id'), discount_id),
  "config_version" = COALESCE(sqlc.narg('config_version'), config_version),
  "provider_cut" = COALESCE(sqlc.narg('provider_cut'), provider_cut),
  "payment_method_list" = COALESCE(
    sqlc.narg('payment_method_list'),
    payment_method_list
  ),
  "updated_at" = now()
WHERE
  id = $1
  and deleted_at is null RETURNING *;

-- name: GetPaymentIntentDetail :one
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
    'id',
    c.id,
    'name',
    c.name,
    'code',
    c.code,
    'created_at',
    c.created_at,
    'status',
    c.status
  ) AS currency,
  json_build_object(
    'id',
    m.id,
    'name',
    m.name,
    'status',
    m.status,
    'email',
    m.email,
    'phone_number',
    m.phone_number,
    'address',
    m.address,
    'merchant_name',
    m.merchant_name,
    'logo',
    m.logo,
    'payment_method_list',
    m.payment_method_list,
    'created_at',
    m.created_at
  ) as merchant,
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
FROM
  payment_intents p
  Join customers cu ON p.customer_id = cu.id
  JOIN currencies c ON p.currency_id = c.id
  Join merchants m ON p.merchant_id = m.id
WHERE
  p.id = $1
  and p.merchant_id = COALESCE(sqlc.narg('merchant_id'), p.merchant_id) group by p.id,m.id,cu.id,c.id;


-- name: CheckWebDiscountUsage :one
WITH customer_usage AS (
    SELECT COUNT(*) AS count
    FROM payment_intents 
    WHERE discount_id = @discount_id::uuid AND customer_id = @customer_id::uuid AND status != 'FAILED'
    GROUP BY discount_id
),
total_usage AS (
    SELECT COUNT(*) AS count
    FROM payment_intents
    WHERE discount_id = @discount_id::uuid AND status != 'FAILED'
    GROUP BY discount_id
),
current_payment_intent_amount AS (
  SELECT amount
  FROM payment_intents
  WHERE id = @id::uuid
)

SELECT 1
FROM discounts d 
WHERE
    d.id = @discount_id::uuid
    AND d.max_redemption_per_user > COALESCE((SELECT count FROM customer_usage), 0)
    AND (
        (d.discount_type = 'FLAT' AND d.max_budget IS NOT NULL AND d.max_budget >= (d.amount * COALESCE((SELECT count FROM total_usage), 0)) + d.amount)
        OR
        ((d.discount_type = 'FLAT' OR d.discount_type = 'PERCENT') AND d.max_redemption IS NOT NULL AND d.max_redemption > COALESCE((SELECT count FROM total_usage), 0))
        OR
        (d.discount_type = 'PERCENT' AND d.max_budget IS NOT NULL AND d.max_budget >= (((SELECT amount FROM current_payment_intent_amount) * d.amount / 100) * COALESCE((SELECT count FROM total_usage), 0)) + ((SELECT amount FROM current_payment_intent_amount) * d.amount / 100))
    );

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