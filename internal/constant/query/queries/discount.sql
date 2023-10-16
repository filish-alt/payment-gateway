-- -- name: CreateMerchantDiscount :one
-- WITH inserted AS (
--   INSERT INTO
--     "merchant_discount" ("discount_code", "merchant_id")
--   VALUES
--     ($1, $2) ON CONFLICT ("discount_code", "merchant_id")
--   DO
--   UPDATE SET "updated_at" = now() RETURNING *
-- )
-- select id,discount_code,merchant_id,status,created_at,updated_at from inserted;

-- -- name: CreateDiscount :one
-- INSERT INTO "discount" ("merchant_discount_id","product_ids","price_ids","payment_method_ids",
-- "max_budget","max_redemption","max_redemption_per_user","effective_to",
-- "effective_from","duration","number_of_cycles","percentage_off","amount_off","currency_id")
-- VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14) 
-- RETURNING 
-- "merchant_discount_id","product_ids","price_ids","payment_method_ids",
-- "max_budget","max_redemption","max_redemption_per_user","effective_to",
-- "effective_from","duration","number_of_cycles","percentage_off","amount_off",
-- "currency_id","status","created_at","updated_at";


-- name: CreateMerchantDiscountnew :one
WITH inserted_merchant AS (
  INSERT INTO "merchant_discount" ("discount_code", "merchant_id")
  VALUES ($1, $2) ON CONFLICT ("discount_code", "merchant_id")
  DO
  UPDATE SET "updated_at" = now() RETURNING *
),
inserted_discount AS (
  INSERT INTO "discount" ("merchant_discount_id","product_ids","price_ids","payment_method_ids",
  "max_budget","max_redemption","max_redemption_per_user","effective_to",
  "effective_from","duration","number_of_cycles","percentage_off","amount_off","currency_id")
  VALUES (
    (SELECT id FROM inserted_merchant),
    $3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15
  ) 
  RETURNING 
  "merchant_discount_id","product_ids","price_ids","payment_method_ids",
  "max_budget","max_redemption","max_redemption_per_user","effective_to",
  "effective_from","duration","number_of_cycles","percentage_off","amount_off",
  "currency_id","status","created_at","updated_at"
)
SELECT
  md.id AS merchant_discount_id,
  md.discount_code AS merchant_discount_code,
  md.merchant_id As merchant_id,
  md.status AS merchant_discount_Status,
  md.created_at AS merchant_discount_created_at,
  md.updated_at AS merchant_discount_updated_at,
  d.product_ids,
  d.price_ids,
  d.payment_method_ids,
  d.max_budget,
  d.max_redemption,
  d.max_redemption_per_user,
  d.effective_to,
  d.effective_from,
  d.duration,
  d.number_of_cycles,
  d.percentage_off,
  d.amount_off,
  d.currency_id,
  d.status,
  d.created_at,
  d.updated_at
FROM inserted_discount AS d
INNER JOIN inserted_merchant AS md ON d.merchant_discount_id = md.id;
