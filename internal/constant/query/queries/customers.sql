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
SELECT
  -- give the period label a concrete type so the AS works
  $2::text         AS period_label,

  COUNT(*) FILTER (
    WHERE c.created_at >= $3
      AND c.created_at <  $4
  )                AS count_current,

  COUNT(*) FILTER (
    WHERE c.created_at >= $5
      AND c.created_at <  $6
  )                AS count_previous,

  (
    COUNT(*) FILTER (
      WHERE c.created_at >= $3
        AND c.created_at <  $4
    )
    -
    COUNT(*) FILTER (
      WHERE c.created_at >= $5
        AND c.created_at <  $6
    )
  )                AS diff,

  CASE
    WHEN COUNT(*) FILTER (
           WHERE c.created_at >= $5
             AND c.created_at <  $6
         ) = 0
    THEN NULL
    ELSE ROUND(
      (
        COUNT(*) FILTER (
          WHERE c.created_at >= $3
            AND c.created_at <  $4
        )
        -
        COUNT(*) FILTER (
          WHERE c.created_at >= $5
            AND c.created_at <  $6
        )
      )::DECIMAL
      /
      COUNT(*) FILTER (
        WHERE c.created_at >= $5
          AND c.created_at <  $6
      )
      * 100,
      2
    )
  END               AS pct_diff
FROM customers c
JOIN merchants m
  ON c.merchant_id = m.id
 AND m.deleted_at IS NULL
WHERE c.merchant_id = $1
  AND c.deleted_at IS NULL
;
