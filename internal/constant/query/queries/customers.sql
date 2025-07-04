-- name: GetCustomerByID :one
SELECT * from customers where id = $1;

-- name: CreateCustomer :one
INSERT INTO "customers" ("merchant_id", "phone_number", "full_name", "email")
VALUES ($1, $2, $3, $4) ON CONFLICT ("merchant_id", "phone_number") where deleted_at is null
DO  
UPDATE SET "full_name" =excluded.full_name,"email" =excluded.email
RETURNING *;

-- name: GetCustomerByPhoneNum :one
SELECT * from customers where phone_number = $1 and merchant_id=$2;

-- name: GetActiveSubscribersMetrics :one
WITH aggregates AS (
  SELECT
    COUNT(DISTINCT c.id) FILTER (
      WHERE c.created_at >= $2
        AND c.created_at <  $3
    ) AS count_current,

    COUNT(DISTINCT c.id) FILTER (
      WHERE c.created_at >= $4
        AND c.created_at <  $5
    ) AS count_previous

  FROM customers c
  JOIN merchants m
    ON c.merchant_id = m.id
   AND m.deleted_at IS NULL
   AND m.status = 'ACTIVE'
  JOIN user_subscriptions us
    ON us.customer_id = c.id
   AND us.deleted_at IS NULL
   AND us.status = 'ACTIVE'
   AND us.cancel_at_period_end = 'NO'
  JOIN user_subscription_payment_methods uspm
    ON uspm.user_subscription_id = us.id
   AND uspm.deleted_at IS NULL
   AND uspm.status = 'ACTIVE'
  JOIN user_mandate um
    ON um.payment_method_id = uspm.id
   AND um.deleted_at IS NULL
   AND um.status = 'ACTIVE'
  JOIN prices prc
    ON prc.id = us.price_id
   AND prc.deleted_at IS NULL
   AND prc.status = 'ACTIVE'
  JOIN products p
    ON p.id = prc.product_id
   AND p.deleted_at IS NULL
   AND p.status = 'ACTIVE'
   AND p.merchant_id = m.id

  WHERE c.merchant_id = $1
    AND c.deleted_at IS NULL
)
SELECT
  a.count_current,
  a.count_previous,

  -- diff = current – previous
  (a.count_current - a.count_previous) AS diff,

  -- pct_diff:
  COALESCE(
    CASE
      WHEN a.count_previous = 0
      THEN (a.count_current * 100)::FLOAT8
      WHEN (a.count_current - a.count_previous) = 0
      THEN 0.0
      ELSE ROUND(
             (
               (a.count_current - a.count_previous)::DECIMAL
               /
               a.count_previous
             ) * 100,
             2
           )::FLOAT8
    END,
    0.0
  )::FLOAT8 AS pct_diff

FROM aggregates a;


-- name: GetIncomingCustomerMetrics :one
WITH aggregates AS (
  SELECT
    COUNT(*) FILTER (
      WHERE c.created_at >= $2
        AND c.created_at <  $3
    ) AS count_current,

    COUNT(*) FILTER (
      WHERE c.created_at >= $4
        AND c.created_at <  $5
    ) AS count_previous

  FROM customers c
  JOIN merchants m
    ON c.merchant_id = m.id
   AND m.deleted_at IS NULL
   AND m.status = 'ACTIVE'
  WHERE c.merchant_id = $1
    AND c.deleted_at IS NULL
)
SELECT
  a.count_current,
  a.count_previous,

  -- diff = current – previous
  (a.count_current - a.count_previous) AS diff,

  -- pct_diff:
  COALESCE(
    CASE
      WHEN a.count_previous = 0
      THEN (a.count_current * 100)::FLOAT8
      WHEN (a.count_current - a.count_previous) = 0
      THEN 0.0
      ELSE ROUND(
             (
               (a.count_current - a.count_previous)::DECIMAL
               /
               a.count_previous
             ) * 100,
             2
           )::FLOAT8
    END,
    0.0
  )::FLOAT8 AS pct_diff

FROM aggregates a;
