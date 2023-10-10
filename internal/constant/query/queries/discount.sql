WITH inserted AS (
  INSERT INTO
    "user_subscriptions" ("customer_id", "price_id","third_party_id","call_back_url","return_url","extra")
  VALUES
    ($1, $2,$3,$4,$5,$6) ON CONFLICT ("discount_code", "merchant_id")
  DO
  UPDATE SET "updated_at" = now() RETURNING *
)
select id,discount_code,merchant_id,status,created_at,updated_at from inserted;