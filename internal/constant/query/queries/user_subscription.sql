-- name: CreateUserSubscription :one
WITH inserted AS (
  INSERT INTO
    "user_subscriptions" ("customer_id", "price_id", "status")
  VALUES
    ($1, $2, 'PENDING') ON CONFLICT ("customer_id", "price_id") 
  DO
  UPDATE SET "customer_id" = excluded."customer_id" RETURNING *
)
SELECT
  inserted.*,
  customers.id AS customer_id,
  customers.full_name AS customer_full_name,
  customers.merchant_id AS merchant_id,
  customers.phone_number AS customer_phone,
  customers.email AS customer_email,
  customers.status AS customer_status,
  customers.created_at AS customer_created_at,
  customers.updated_at AS customer_updated_at,
  prices.id AS price_id,
  prices.name AS price_name,
  prices.currency_id AS price_currency_id,
  prices.amount AS price_amount,
  prices.expiration AS price_expiration,
  prices.status AS price_status,
  prices.frequency AS price_frequency,
  prices.recurring_cycle AS price_recurring_cycle,
  prices.product_id AS price_product_id,
  prices.description AS price_description,
  prices.created_at AS price_created_at,
  prices.updated_at AS price_updated_at
FROM
  inserted
  JOIN customers ON inserted.customer_id = customers.id
  JOIN prices ON inserted.price_id = prices.id;