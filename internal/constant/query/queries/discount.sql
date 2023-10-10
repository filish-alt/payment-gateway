-- name: CreateMerchantDiscount :one
WITH inserted AS (
  INSERT INTO
    "merchant_discount" ("discount_code", "merchant_id")
  VALUES
    ($1, $2) ON CONFLICT ("discount_code", "merchant_id")
  DO
  UPDATE SET "updated_at" = now() RETURNING *
)
select id,discount_code,merchant_id,status,created_at,updated_at from inserted;

-- name: CreateDiscount :one
INSERT INTO "discount" ("merchant_discount_id","product_ids","price_ids","payment_method_ids",
"max_budget","max_redemption","max_redemption_per_user","effective_to",
"effective_from","duration","number_of_cycles","percentage_off","amount_off","currency_id")
VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14) 
RETURNING 
"merchant_discount_id","product_ids","price_ids","payment_method_ids",
"max_budget","max_redemption","max_redemption_per_user","effective_to",
"effective_from","duration","number_of_cycles","percentage_off","amount_off",
"currency_id","status","created_at","updated_at";

