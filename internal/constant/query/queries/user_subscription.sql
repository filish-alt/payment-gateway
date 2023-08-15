-- name: CreateUserSubscription :one
WITH inserted AS (
  INSERT INTO
    "user_subscriptions" ("customer_id", "price_id")
  VALUES
    ($1, $2) ON CONFLICT ("customer_id", "price_id") 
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


-- name: UpdateUserSubscription :one
WITH customer_data AS (
    SELECT
    customers.id AS customer_id,
    customers.full_name AS customer_full_name,
    customers.merchant_id AS merchant_id,
    customers.phone_number AS customer_phone,
    customers.email AS customer_email,
    customers.status AS customer_status,
    customers.created_at AS customer_created_at,
    customers.updated_at AS customer_updated_at
  FROM customers
  JOIN user_subscriptions AS us ON customers.id = us.customer_id
),
price_data AS (
  SELECT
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
  FROM prices
  JOIN user_subscriptions AS us ON prices.id = us.price_id
)

UPDATE "user_subscriptions"
SET
"last_paid" = COALESCE(sqlc.narg('last_paid'), us.last_paid),
"status" = COALESCE(sqlc.narg('status'), us.status),
"next_payment_expected" = COALESCE(sqlc.narg('next_payment_expected'), us.next_payment_expected),
"total_cycles_paid" = COALESCE(sqlc.narg('total_cycles_paid'), us.total_cycles_paid),
"remark" = COALESCE(sqlc.narg('remark'), us.remark),
"processor_initiated" = COALESCE(sqlc.narg('processor_initiated'), us.processor_initiated),
"trial_start" = COALESCE(sqlc.narg('trial_start'), us.trial_start),
"cancelled_at" = COALESCE(sqlc.narg('cancelled_at'), us.cancelled_at),
"trial_end" = COALESCE(sqlc.narg('trial_end'), us.trial_end),
"current_period_start" = COALESCE(sqlc.narg('current_period_start'), us.current_period_start),
"current_period_end" = COALESCE(sqlc.narg('current_period_end'), us.current_period_end),
"require_payment_initiation" = COALESCE(sqlc.narg('require_payment_initiation'), us.require_payment_initiation),
"updated_at"=now()
WHERE us.id = $1
RETURNING id, last_paid,
status,
next_payment_expected,
total_cycles_paid,
remark,
processor_initiated,
trial_start,
trial_end,
current_period_start,
current_period_end,
cancelled_at,
require_payment_initiation,
updated_at,created_at;


-- name: GetUserSubscriptionByID :one
SELECT us.*,
cu.id AS customer_id,
cu.full_name AS customer_full_name,
cu.merchant_id AS merchant_id,
cu.phone_number AS customer_phone,
cu.email AS customer_email,
cu.status AS customer_status,
cu.created_at AS customer_created_at,
cu.updated_at AS customer_updated_at,
pr.id AS price_id,
pr.name AS price_name,
pr.currency_id AS price_currency_id,
pr.amount AS price_amount,
pr.expiration AS price_expiration,
pr.status AS price_status,
pr.frequency AS price_frequency,
pr.recurring_cycle AS price_recurring_cycle,
pr.product_id AS price_product_id,
pr.description AS price_description,
pr.created_at AS price_created_at,
pr.updated_at AS price_updated_at
from user_subscriptions us
JOIN customers cu ON us.customer_id = cu.id
JOIN prices pr ON us.price_id = pr.id
WHERE us.id =$1 and pr.deleted_at is null and cu.deleted_at is null and us.deleted_at is null;
