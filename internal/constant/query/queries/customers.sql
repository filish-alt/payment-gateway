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
      WHERE us.created_at BETWEEN @curr_window_start AND @curr_window_end
    ) AS count_current,

    COUNT(DISTINCT c.id) FILTER (
      WHERE us.created_at BETWEEN @prev_window_start AND @prev_window_end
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
      WHERE c.created_at BETWEEN @curr_window_start AND @curr_window_end
    ) AS count_current,

    COUNT(*) FILTER (
      WHERE c.created_at BETWEEN @prev_window_start AND @prev_window_end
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
