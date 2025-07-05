-- name: CreateMerchantDiscountnew :one
WITH inserted_discount_codes AS (
  INSERT INTO "discount_codes" ("code", "merchant_id","status")
  VALUES ($1, $2,'ACTIVE') ON CONFLICT ("code", "merchant_id") where (deleted_at is null)
  DO UPDATE SET "updated_at" = now() RETURNING *
),
inserted_discount AS (
  INSERT INTO "discounts" ("discount_codes_id","payment_type","payment_method_ids",
  "max_budget","max_redemption","max_redemption_per_user","effective_to",
  "effective_from","duration","number_of_cycles","discount_type","amount","currency_id")
  VALUES (
    (SELECT id FROM inserted_discount_codes),
    $3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14
  ) 
  RETURNING 
  "id","payment_type","discount_codes_id","payment_method_ids",
  "max_budget","max_redemption","max_redemption_per_user","effective_to",
  "effective_from","duration","number_of_cycles","discount_type","amount",
  "currency_id","status","created_at","updated_at"
)
SELECT
  md.id AS discount_codes_id,
  md.code AS merchant_discount_code,
  md.merchant_id As merchant_id,
  md.status AS merchant_discount_Status,
  md.created_at AS merchant_discount_created_at,
  md.updated_at AS merchant_discount_updated_at,
  d.id,
  d.payment_type,
  d.payment_method_ids,
  d.max_budget,
  d.max_redemption,
  d.max_redemption_per_user,
  d.effective_to,
  d.effective_from,
  d.duration,
  d.number_of_cycles,
  d.discount_type,
  d.currency_id,
  d.status,
  d.amount,
  d.created_at,
  d.updated_at
FROM inserted_discount AS d
INNER JOIN inserted_discount_codes AS md ON d.discount_codes_id = md.id;

-- name: GetActiveSubscriptionDiscount :one
  SELECT
  md.id AS discount_codes_id,
  md.code AS merchant_discount_code,
  md.merchant_id As merchant_id,
  md.status AS merchant_discount_Status,
  md.created_at AS merchant_discount_created_at,
  md.updated_at AS merchant_discount_updated_at,
  d.id,
  d.payment_type,
  d.payment_method_ids,
  d.max_budget,
  d.max_redemption,
  d.max_redemption_per_user,
  d.effective_to,
  d.effective_from,
  d.duration,
  d.number_of_cycles,
  d.discount_type,
  d.currency_id,
  d.status,
  d.amount,
  d.created_at,
  d.updated_at,
  pd.id as per_subscription_plan_id,
  pd.amount as per_subscription_plan_amount,
  pd.price_id as per_subscription_plan_price_id,
  pd.discount_id as per_subscription_plan_discount_id,
  pd.created_at as per_subscription_plan_created_at,
  pd.updated_at as per_subscription_plan_updated_at
FROM discount_codes md 
JOIN discounts d ON md.id = d.discount_codes_id
JOIN plan_discounts pd ON pd.discount_id=d.id
WHERE md.code = $1 AND md.merchant_id = $2
  AND d.status = 'ACTIVE' and md.status='ACTIVE' And d.payment_type='RECURRING'
  AND pd.price_id=$3
  AND (
    (d.payment_method_ids IS NULL) OR (sqlc.narg('payment_method_ids')::uuid IS NULL) OR @payment_method_ids::uuid = ANY(d.payment_method_ids)
  )
  AND d.effective_from<now() And d.effective_to>now();
  
-- name: GetActivePaymentDiscount :one
  SELECT
  md.id AS discount_codes_id,
  md.code AS merchant_discount_code,
  md.merchant_id As merchant_id,
  md.status AS merchant_discount_Status,
  md.created_at AS merchant_discount_created_at,
  md.updated_at AS merchant_discount_updated_at,
  d.id,
  d.payment_type,
  d.payment_method_ids,
  d.max_budget,
  d.max_redemption,
  d.max_redemption_per_user,
  d.effective_to,
  d.effective_from,
  d.duration,
  d.number_of_cycles,
  d.discount_type,
  d.currency_id,
  d.amount,
  d.status,
  d.created_at,
  d.updated_at
FROM discount_codes md 
JOIN discounts d ON md.id = d.discount_codes_id
WHERE md.code = $1 AND md.merchant_id = $2
  AND d.status = 'ACTIVE' and md.status='ACTIVE'
  And d.payment_type='ONETIME'
  AND (
    (d.payment_method_ids IS NULL) OR (sqlc.narg('payment_method_ids')::uuid IS NULL) OR @payment_method_ids::uuid = ANY(d.payment_method_ids)
  )
  AND d.effective_from<now() And d.effective_to>now();


-- name: UpdateDiscount :one
UPDATE discounts d SET 
  "status" = COALESCE(sqlc.narg('status'), status),
  "payment_method_ids" =COALESCE(sqlc.narg('payment_method_ids'), payment_method_ids),
  "max_budget" = COALESCE(sqlc.narg('max_budget'), max_budget),
  "max_redemption" = COALESCE(sqlc.narg('max_redemption'), max_redemption),
  "max_redemption_per_user" = COALESCE(sqlc.narg('max_redemption_per_user'), max_redemption_per_user),
  "effective_to" = COALESCE(sqlc.narg('effective_to'), effective_to),
  "effective_from" = COALESCE(sqlc.narg('effective_from'), effective_from),
  "updated_at" = NOW()
WHERE id = $1
RETURNING
  d.id,
  d.payment_type,
  d.payment_method_ids,
  d.max_budget,
  d.max_redemption,
  d.max_redemption_per_user,
  d.effective_to,
  d.effective_from,
  d.duration,
  d.number_of_cycles,
  d.discount_type,
  d.currency_id,
  d.amount,
  d.status,
  d.created_at,
  d.updated_at;


-- name: GetDiscountByID :one
SELECT 
  md.id AS discount_codes_id,
  md.code AS merchant_discount_code,
  md.merchant_id As merchant_id,
  md.status AS merchant_discount_Status,
  md.created_at AS merchant_discount_created_at,
  md.updated_at AS merchant_discount_updated_at,
  d.id,
  d.payment_type,
  d.payment_method_ids,
  d.max_budget,
  d.max_redemption,
  d.max_redemption_per_user,
  d.effective_to,
  d.effective_from,
  d.duration,
  d.number_of_cycles,
  d.discount_type,
  d.currency_id,
  d.status,
  d.amount,
  d.created_at,
  d.updated_at
FROM discounts d 
JOIN discount_codes md ON md.id = d.discount_codes_id
WHERE d.id=$1 AND md.merchant_id=COALESCE(sqlc.narg('merchant_id'),md.merchant_id) AND md.deleted_at IS NULL AND d.deleted_at IS NULL;

-- name: GetDiscountByPriceID :one
SELECT 
  md.id AS discount_codes_id,
  md.code AS merchant_discount_code,
  md.merchant_id As merchant_id,
  md.status AS merchant_discount_Status,
  md.created_at AS merchant_discount_created_at,
  md.updated_at AS merchant_discount_updated_at,
  pd.id AS plan_discount_id,
  pd.discount_id AS plan_discount_discount_id,
  pd.price_id AS plan_discount_price_id,
  pd.amount AS pland_discount_amount,
  pd.created_at AS plan_discount_created_at,
  pd.updated_at AS plan_discount_updated_at,
  d.id,
  d.payment_type,
  d.payment_method_ids,
  d.max_budget,
  d.max_redemption,
  d.max_redemption_per_user,
  d.effective_to,
  d.effective_from,
  d.duration,
  d.number_of_cycles,
  d.discount_type,
  d.currency_id,
  d.status,
  d.amount,
  d.created_at,
  d.updated_at
FROM discounts d 
JOIN discount_codes md ON md.id = d.discount_codes_id
JOIN plan_discounts pd ON pd.discount_id=d.id
WHERE pd.price_id=$2
AND d.id=$1 AND md.merchant_id=COALESCE(sqlc.narg('merchant_id'),md.merchant_id) AND md.deleted_at IS NULL AND d.deleted_at IS NULL;

-- name: ValidateDiscountCode :one
SELECT * FROM discount_codes WHERE code=$1 AND merchant_id=$2; 

-- name: CreatePlanDiscount :exec
INSERT INTO plan_discounts (discount_id, price_id, amount)
SELECT @discount_id, @price_id, @amount;

-- name: GetPlanDiscountByDiscountID :many
select * from plan_discounts where discount_id=$1;

-- name: InactiveDiscounts :exec
WITH target_discount AS (
  SELECT d.discount_codes_id 
  FROM discounts d 
  WHERE d.id = $1
)
UPDATE discounts d
SET status = 'INACTIVE',
    updated_at = NOW()
FROM target_discount td    
WHERE d.discount_codes_id = td.discount_codes_id AND d.status = 'ACTIVE';

-- name: CreateMerchantAutomaticDiscount :one
WITH inserted_discount_codes AS (
  INSERT INTO "discount_codes" ("merchant_id","is_automatic","status")
  VALUES ($1, 'YES','ACTIVE') ON CONFLICT ("is_automatic", "merchant_id") 
  WHERE is_automatic = 'YES' AND deleted_at IS NULL
  DO UPDATE SET "updated_at" = now() RETURNING *
),
inserted_discount AS (
  INSERT INTO "discounts" ("discount_codes_id","payment_type","payment_method_ids",
  "max_budget","max_redemption","max_redemption_per_user","effective_to",
  "effective_from","duration","number_of_cycles","discount_type","amount","currency_id")
  VALUES (
    (SELECT id FROM inserted_discount_codes),
    $2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13
  ) 
  RETURNING 
  "id","payment_type","discount_codes_id","payment_method_ids",
  "max_budget","max_redemption","max_redemption_per_user","effective_to",
  "effective_from","duration","number_of_cycles","discount_type","amount",
  "currency_id","status","created_at","updated_at"
)
SELECT
  md.id AS discount_codes_id,
  md.is_automatic AS discount_code_automatic,
  md.merchant_id As merchant_id,
  md.status AS merchant_discount_Status,
  md.created_at AS merchant_discount_created_at,
  md.updated_at AS merchant_discount_updated_at,
  d.id,
  d.payment_type,
  d.payment_method_ids,
  d.max_budget,
  d.max_redemption,
  d.max_redemption_per_user,
  d.effective_to,
  d.effective_from,
  d.duration,
  d.number_of_cycles,
  d.discount_type,
  d.currency_id,
  d.status,
  d.amount,
  d.created_at,
  d.updated_at
FROM inserted_discount AS d
INNER JOIN inserted_discount_codes AS md ON d.discount_codes_id = md.id;

-- name: GetActiveAutomaticOneTimeDiscount :one
  SELECT
  md.id AS discount_codes_id,
  md.is_automatic AS discount_code_automatic,
  md.merchant_id As merchant_id,
  md.status AS merchant_discount_Status,
  md.created_at AS merchant_discount_created_at,
  md.updated_at AS merchant_discount_updated_at,
  d.id,
  d.payment_type,
  d.payment_method_ids,
  d.max_budget,
  d.max_redemption,
  d.max_redemption_per_user,
  d.effective_to,
  d.effective_from,
  d.duration,
  d.number_of_cycles,
  d.discount_type,
  d.currency_id,
  d.amount,
  d.status,
  d.created_at,
  d.updated_at
FROM discount_codes md 
JOIN discounts d ON md.id = d.discount_codes_id
WHERE md.is_automatic = 'YES' AND md.merchant_id = $1
  AND d.status = 'ACTIVE' and md.status='ACTIVE'
  And d.payment_type='ONETIME'
  AND (
    (d.payment_method_ids IS NULL) OR (sqlc.narg('payment_method_ids')::uuid IS NULL) OR @payment_method_ids::uuid = ANY(d.payment_method_ids)
  )
  AND d.effective_from<now() And d.effective_to>now();

-- name: GetActiveAutomaticRecurringDiscount :one
SELECT
  md.id AS discount_codes_id,
  md.is_automatic AS discount_code_automatic,
  md.merchant_id As merchant_id,
  md.status AS merchant_discount_Status,
  md.created_at AS merchant_discount_created_at,
  md.updated_at AS merchant_discount_updated_at,
  d.id,
  d.payment_type,
  d.payment_method_ids,
  d.max_budget,
  d.max_redemption,
  d.max_redemption_per_user,
  d.effective_to,
  d.effective_from,
  d.duration,
  d.number_of_cycles,
  d.discount_type,
  d.currency_id,
  d.status,
  d.amount,
  d.created_at,
  d.updated_at,
  pd.id as per_subscription_plan_id,
  pd.amount as per_subscription_plan_amount,
  pd.price_id as per_subscription_plan_price_id,
  pd.discount_id as per_subscription_plan_discount_id,
  pd.created_at as per_subscription_plan_created_at,
  pd.updated_at as per_subscription_plan_updated_at
FROM discount_codes md 
JOIN discounts d ON md.id = d.discount_codes_id
JOIN plan_discounts pd ON pd.discount_id=d.id
WHERE md.is_automatic = 'YES'
  AND md.merchant_id = sqlc.arg('merchant_id')
  AND d.status = 'ACTIVE'
  AND md.status = 'ACTIVE'
  AND d.payment_type = 'RECURRING'
  AND pd.price_id = sqlc.arg('price_id')
  AND (
    (d.payment_method_ids IS NULL)
    OR (sqlc.narg('payment_method_ids')::uuid IS NULL)
    OR sqlc.arg('payment_method_ids')::uuid = ANY(d.payment_method_ids)
  )
  AND d.effective_from < now()
  AND d.effective_to > now();
