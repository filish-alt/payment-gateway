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

-- name: GetIncomingCustomerMetrics :one
-- @param merchant_id uuid
-- @param curr_window_start timestamptz
-- @param curr_window_end timestamptz
-- @param prev_window_start timestamptz
-- @param prev_window_end timestamptz
SELECT
  COUNT(*) FILTER (
    WHERE c.created_at >= $2
      AND c.created_at <  $3
  ) AS count_current,

  COUNT(*) FILTER (
    WHERE c.created_at >= $4
      AND c.created_at <  $5
  ) AS count_previous,

  (
    COUNT(*) FILTER (
      WHERE c.created_at >= $2
        AND c.created_at <  $3
    )
    -
    COUNT(*) FILTER (
      WHERE c.created_at >= $4
        AND c.created_at <  $5
    )
  ) AS diff,

  COALESCE(
    CASE
      WHEN COUNT(*) FILTER (
            WHERE c.created_at >= $4
              AND c.created_at <  $5
          ) = 0
      THEN 100.0
      WHEN (
            COUNT(*) FILTER (
              WHERE c.created_at >= $2
                AND c.created_at <  $3
            )
            -
            COUNT(*) FILTER (
              WHERE c.created_at >= $4
                AND c.created_at <  $5
            )
          ) = 0
      THEN 0.0
      ELSE ROUND(
        (
          (
            COUNT(*) FILTER (
              WHERE c.created_at >= $2
                AND c.created_at <  $3
            )
            -
            COUNT(*) FILTER (
              WHERE c.created_at >= $4
                AND c.created_at <  $5
            )
          )::DECIMAL
          /
          COUNT(*) FILTER (
            WHERE c.created_at >= $4
              AND c.created_at <  $5
          )
        ) * 100,
        2
      )
    END,
    0.0
  )::FLOAT8 AS pct_diff
FROM customers c
JOIN merchants m ON c.merchant_id = m.id AND m.deleted_at IS NULL
WHERE c.merchant_id = $1
  AND c.deleted_at IS NULL;
