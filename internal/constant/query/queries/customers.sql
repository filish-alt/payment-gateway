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

-- name: PaymentTypeSummaryByMerchant :one
with payment_data AS (
  SELECT
    pi.payment_type,
    t.payment_method AS method_id,
    t.amount as amount,
    pm.name AS method_name
  FROM payment_intents pi
  JOIN transactions t ON pi.id = t.payment_id AND t.status = 'SUCCEEDED' AND t.deleted_at IS NULL
  Join currencies c on pi.currency_id = c.id and c.code='ETB' and c.status='ACTIVE'
  JOIN payment_methods pm ON t.payment_method = pm.id
  WHERE pi.merchant_id = $1
    AND pi.status = 'SUCCEEDED'
    AND pi.deleted_at IS NULL
    AND pi.created_at BETWEEN @curr_window_start AND @curr_window_end
),
aggregates AS (
  SELECT
    COUNT(*) AS total_count,
    COALESCE(SUM(CASE WHEN payment_type = 'RECURRING' THEN amount END), 0)::DECIMAL AS subscription_total,
    COALESCE(SUM(CASE WHEN payment_type = 'ONETIME' THEN amount END), 0)::DECIMAL AS onetime_total,
    COALESCE(SUM(CASE WHEN payment_type = 'BILLER' THEN amount END), 0)::DECIMAL AS biller_total
  FROM payment_data
),
method_counts AS (
  SELECT
    method_id,
    method_name,
    COUNT(*) AS count,
    ROUND((COUNT(*) * 100.0) / GREATEST((SELECT total_count FROM aggregates), 1), 2) AS pct
  FROM payment_data
  GROUP BY method_id, method_name
)
SELECT
  subscription_total,
  onetime_total,
  biller_total,
  ROUND(
    CASE
      WHEN (subscription_total + onetime_total + biller_total) > 0
      THEN (subscription_total * 100.0) / (subscription_total + onetime_total + biller_total)
      ELSE 0
    END
  , 2)::FLOAT8 AS subscription_pct,
  ROUND(
    CASE
      WHEN (subscription_total + onetime_total + biller_total) > 0
      THEN (onetime_total * 100.0) / (subscription_total + onetime_total + biller_total)
      ELSE 0
    END
  , 2)::FLOAT8 AS onetime_pct,
  ROUND(
    CASE
      WHEN (subscription_total + onetime_total + biller_total) > 0
      THEN (biller_total * 100.0) / (subscription_total + onetime_total + biller_total)
      ELSE 0
    END
  , 2)::FLOAT8 AS biller_pct,
    (SELECT json_agg(json_build_object(
      'id', method_id,
      'name', method_name,
      'count', count,
      'pct', pct
    )) FROM method_counts) AS payment_methods
FROM aggregates;


-- name: GetCustomerByPhoneNumNoMerchant :one
SELECT * from customers where phone_number = $1;
