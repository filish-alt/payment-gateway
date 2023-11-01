-- name: CreateMerchantDiscountnew :one
WITH inserted_discount_codes AS (
  INSERT INTO "discount_codes" ("code", "merchant_id")
  VALUES ($1, $2) ON CONFLICT ("code", "merchant_id") where (deleted_at is null)
  DO
  UPDATE SET "updated_at" = now() RETURNING *
),
inserted_discount AS (
  INSERT INTO "discounts" ("discount_codes_id","price_ids","payment_method_ids",
  "max_budget","max_redemption","max_redemption_per_user","effective_to",
  "effective_from","duration","number_of_cycles","discount_type","amount","currency_id")
  VALUES (
    (SELECT id FROM inserted_discount_codes),
    $3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14
  ) 
  RETURNING 
  "id","discount_codes_id","price_ids","payment_method_ids",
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
  d.price_ids,
  d.payment_method_ids,
  d.max_budget,
  d.max_redemption,
  d.max_redemption_per_user,
  d.effective_to,
  d.effective_from,
  d.duration,
  d.number_of_cycles,
  d.discount_type,
  d.amount,
  d.currency_id,
  d.status,
  d.created_at,
  d.updated_at
FROM inserted_discount AS d
INNER JOIN inserted_discount_codes AS md ON d.discount_codes_id = md.id;

-- name: FetchActiveDiscountByCode :one
  SELECT
  md.id AS discount_codes_id,
  md.code AS merchant_discount_code,
  md.merchant_id As merchant_id,
  md.status AS merchant_discount_Status,
  md.created_at AS merchant_discount_created_at,
  md.updated_at AS merchant_discount_updated_at,
  d.id,
  d.price_ids,
  d.payment_method_ids,
  d.max_budget,
  d.max_redemption,
  d.max_redemption_per_user,
  d.effective_to,
  d.effective_from,
  d.duration,
  d.number_of_cycles,
  d.discount_type,
  d.amount,
  d.currency_id,
  d.status,
  d.created_at,
  d.updated_at
FROM discount_codes md 
JOIN discounts d ON md.id = d.discount_codes_id
WHERE md.code = $1
  AND d.status = 'ACTIVE'
  AND (
    ($2::uuid) = ANY(d.price_ids) OR
    (d.price_ids IS NULL AND EXISTS (SELECT 1 FROM prices pr WHERE pr.id = $2 AND pr.currency_id = d.currency_id))
  )
  AND (
    ($3::uuid IS NULL OR $3::uuid = ANY(d.payment_method_ids)) OR
    (d.payment_method_ids IS NULL)
  )
  AND d.effective_from<now() And d.effective_to>now();

-- name: UpdateDiscount :one
UPDATE discounts d SET 
  "status" = COALESCE(sqlc.narg('status'), status),
  "price_ids" = ARRAY(
    SELECT unnest(
      ARRAY(
        SELECT DISTINCT unnest(
          ARRAY_CAT(
            COALESCE(sqlc.narg('price_ids'), '{}'::uuid[]),
            ARRAY_REMOVE(price_ids, NULL)
          )
        )
      )
    )
  ),
  "payment_method_ids" = ARRAY(
    SELECT unnest(
      ARRAY(
        SELECT DISTINCT unnest(
          ARRAY_CAT(
            COALESCE(sqlc.narg('payment_method_ids'), '{}'::uuid[]),
            ARRAY_REMOVE(payment_method_ids, NULL)
          )
        )
      )
    )
  ),
  "max_budget" = COALESCE(sqlc.narg('max_budget'), max_budget),
  "max_redemption" = COALESCE(sqlc.narg('max_redemption'), max_redemption),
  "effective_to" = COALESCE(sqlc.narg('effective_to'), effective_to),
  "effective_from" = COALESCE(sqlc.narg('effective_from'), effective_from),
  "updated_at" = NOW()
WHERE id = $1
RETURNING
  d.id,
  d.price_ids,
  d.payment_method_ids,
  d.max_budget,
  d.max_redemption,
  d.max_redemption_per_user,
  d.effective_to,
  d.effective_from,
  d.duration,
  d.number_of_cycles,
  d.discount_type,
  d.amount,
  d.currency_id,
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
  d.price_ids,
  d.payment_method_ids,
  d.max_budget,
  d.max_redemption,
  d.max_redemption_per_user,
  d.effective_to,
  d.effective_from,
  d.duration,
  d.number_of_cycles,
  d.discount_type,
  d.amount,
  d.currency_id,
  d.status,
  d.created_at,
  d.updated_at
  from discounts d 
  join discount_codes md on md.id = d.discount_codes_id
  where d.id=$1;