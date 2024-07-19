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
JOIN per_subscription_plan_discounts pd ON pd.discount_id=d.id
WHERE md.code = $1
  AND d.status = 'ACTIVE' and md.status='ACTIVE' And d.payment_type='RECURRING'
  AND pd.price_id=$2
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
WHERE md.code = $1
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
select 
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
  from discounts d 
  join discount_codes md on md.id = d.discount_codes_id
  Left JOIN per_subscription_plan_discounts pd on pd.discount_id=d.id
  where pd.price_id=COALESCE(sqlc.narg('price_id'),pd.price_id)
  and d.id=$1 and md.merchant_id=COALESCE(sqlc.narg('merchant_id'),md.merchant_id) and md.deleted_at is null and d.deleted_at is null;
-- name: ValidateDiscountCode :one
select * from discount_codes where code=$1; 

-- name: CreatePriceDiscountAmounts :exec
INSERT INTO per_subscription_plan_discounts (discount_id, price_id, amount)
SELECT @discount_id, @price_id, @amount;

-- name: GetPerPlanDiscountByDiscountID :many
select * from per_subscription_plan_discounts where discount_id=$1;