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
  customers.full_name AS customer_full_name,
  customers.business_id AS business_id,
  customers.phone_number AS customer_phone,
  customers.email AS customer_email,
  prices.name AS price_name,
  prices.amount AS price_amount,
  prices.product_id AS product_id,
  prices.description AS price_description
FROM
  inserted
  JOIN customers ON inserted.customer_id = customers.id
  JOIN prices ON inserted.price_id = prices.id;