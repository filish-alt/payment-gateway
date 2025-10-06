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
    "channel",
    "payment_link_id",
    "provider_cut",
    "wallet_id",
    "payer_user_id",
    "participant_user_id",
    "bill_share_id",
    "participant_id",
    "provider_trans_id",
    "payment_method_id",
    "trans_time",
    "acc_transaction_id"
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
    $20,
    $21,
    $22,
    $23,
    $24,
    $25,
    $26,
    $27,
    $28,
    $29,
    $30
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
  "provider_trans_id" = COALESCE(sqlc.narg('provider_trans_id'), provider_trans_id),
  "payment_method_id" = COALESCE(sqlc.narg('payment_method_id'), payment_method_id),
  "trans_time" = COALESCE(sqlc.narg('trans_time'), trans_time),
  "acc_transaction_id" = COALESCE(sqlc.narg('acc_transaction_id'), acc_transaction_id),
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
LEFT JOIN customers cu ON p.customer_id = cu.id
LEFT JOIN currencies c ON p.currency_id = c.id
LEFT JOIN merchants m ON p.merchant_id = m.id
LEFT JOIN wallets w ON p.wallet_id = w.id
WHERE p.id = $1
  AND (p.merchant_id = COALESCE(sqlc.narg('merchant_id'), p.merchant_id) OR (p.payment_type = 'P2P' OR p.payment_type = 'TOPUP'));


-- name: CheckWebDiscountUsage :one
WITH usage_stats AS (
  SELECT 
    COUNT(*) FILTER (WHERE customer_id = @customer_id::uuid) AS customer_count,
    COUNT(*) AS total_count
  FROM payment_intents 
  WHERE discount_id = @discount_id::uuid 
    AND status NOT IN ('FAILED', 'EXPIRED')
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

-- name: ValidateDiscountRedemption :one
WITH customer_info AS (
  SELECT id, merchant_id 
  FROM customers 
   WHERE phone_number= @phone_number and customers.merchant_id= @merchant_id
  LIMIT 1
),
discount_usage AS (
  SELECT     
    COUNT(*) FILTER (WHERE ci.id IS NOT NULL AND ci.id = pi.customer_id) AS customer_usage_count,
    COUNT(*) AS total_usage_count
  FROM payment_intents pi
  LEFT JOIN customer_info ci ON true  
  WHERE pi.discount_id =  @discount_id
    AND (pi.status != 'FAILED' AND pi.status != 'EXPIRED')
),
current_amount AS (
  SELECT @amount::numeric AS amount 
)
SELECT 1
FROM discounts d
CROSS JOIN current_amount ca
WHERE d.id =  @discount_id
  AND      d.max_redemption_per_user > COALESCE(
       (SELECT customer_usage_count FROM discount_usage), 0
     )
   AND (
    -- FLAT discount budget check
    (d.discount_type = 'FLAT' AND d.max_budget >= 
      (d.amount * COALESCE((SELECT total_usage_count FROM discount_usage), 0) + d.amount))
    OR 
    -- General redemption limit check
    (d.max_redemption > COALESCE((SELECT total_usage_count FROM discount_usage), 0))
    OR
    -- PERCENT discount budget check
    (d.discount_type = 'PERCENT' AND d.max_budget >= 
      ((ca.amount * d.amount / 100) * 
      (COALESCE((SELECT total_usage_count FROM discount_usage), 0) + 1))
  ));

-- name: GetPaymentIntentsByUserSubscriptionID :many
SELECT *
FROM payment_intents pi
JOIN user_subscription_payment_methods uspm ON pi.user_subscription_method_id = uspm.id
WHERE uspm.user_subscription_id = $1
  AND pi.deleted_at IS NULL
ORDER BY pi.created_at DESC;

-- name: GetTransactionSummaryWithPeriod :many
WITH time_periods AS (
  SELECT
    CASE
      WHEN sqlc.arg(compared_by) = 'DAY' THEN DATE_TRUNC('day',created_at)
      WHEN sqlc.arg(compared_by) = 'WEEK' THEN DATE_TRUNC('week', created_at)
      WHEN sqlc.arg(compared_by) = 'MONTH' THEN DATE_TRUNC('month', created_at)
      WHEN sqlc.arg(compared_by) = 'YEAR' THEN DATE_TRUNC('year', created_at)
  END AS period,
      amount
  FROM payment_intents
  WHERE payment_type = COALESCE(sqlc.narg('payment_type'),payment_type)
    AND merchant_id = sqlc.arg(merchant_id)
    AND created_at BETWEEN sqlc.arg(start_time) AND sqlc.arg(end_time)
    AND status='SUCCEEDED'
)
SELECT
  period::TIMESTAMPTZ,
  COUNT(*) AS transaction_count,
  COALESCE(SUM(amount), 0)::DECIMAL AS total_amount
FROM time_periods
GROUP BY period
ORDER BY period desc;

-- name: ListUserMoneyRequests :many
SELECT 
  p.*
FROM payment_intents p
WHERE p.payment_type = 'P2P' 
  AND p.deleted_at IS NULL
  AND (
    (sqlc.narg('user_type')::text = 'FromUser' AND p.payer_user_id = sqlc.arg('user_id'))
    OR (sqlc.narg('user_type')::text = 'Requester' AND p.participant_user_id = sqlc.arg('user_id'))
    OR (sqlc.narg('user_type')::text IS NULL AND (p.payer_user_id = sqlc.arg('user_id') OR p.participant_user_id = sqlc.arg('user_id')))
  )
  AND (sqlc.narg('status')::payment_status IS NULL OR p.status = sqlc.narg('status')::payment_status)
  AND (sqlc.narg('start_date')::timestamptz IS NULL OR p.created_at >= sqlc.narg('start_date')::timestamptz)
  AND (sqlc.narg('end_date')::timestamptz IS NULL OR p.created_at <= sqlc.narg('end_date')::timestamptz)
ORDER BY p.created_at DESC
LIMIT COALESCE(sqlc.narg('limit'), 50)
OFFSET COALESCE(sqlc.narg('offset'), 0);

-- name: CheckTransactionExists :one
SELECT EXISTS (
  SELECT 1
  FROM payment_intents
  WHERE provider_trans_id = $1 
    AND payment_method_id = $2 
    AND deleted_at IS NULL
) AS transaction_exists;

-- name: GetExpiredPaymentIntents :many
SELECT *
FROM payment_intents
WHERE status IN ('PENDING', 'PROCESSING')
  AND deleted_at IS NULL
  AND created_at < NOW() - make_interval(days => $1);


