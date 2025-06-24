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
WITH params AS (
  SELECT
    $1::UUID         AS merchant_id,
    $2::TEXT         AS period_label,
    $3::TIMESTAMPTZ  AS curr_window_start,
    $4::TIMESTAMPTZ  AS curr_window_end,
    $5::TIMESTAMPTZ  AS prev_window_start,
    $6::TIMESTAMPTZ  AS prev_window_end
)
SELECT
  p.period_label,

  COUNT(*) FILTER (
    WHERE c.created_at >= p.curr_window_start
      AND c.created_at <  p.curr_window_end
  )                AS count_current,

  COUNT(*) FILTER (
    WHERE c.created_at >= p.prev_window_start
      AND c.created_at <  p.prev_window_end
  )                AS count_previous,

  (
    COUNT(*) FILTER (
      WHERE c.created_at >= p.curr_window_start
        AND c.created_at <  p.curr_window_end
    )
    -
    COUNT(*) FILTER (
      WHERE c.created_at >= p.prev_window_start
        AND c.created_at <  p.prev_window_end
    )
  )                AS diff,

  CASE
    WHEN COUNT(*) FILTER (
           WHERE c.created_at >= p.prev_window_start
             AND c.created_at <  p.prev_window_end
         ) = 0
    THEN NULL
    ELSE ROUND(
      (
        COUNT(*) FILTER (
          WHERE c.created_at >= p.curr_window_start
            AND c.created_at <  p.curr_window_end
        )
        -
        COUNT(*) FILTER (
          WHERE c.created_at >= p.prev_window_start
            AND c.created_at <  p.prev_window_end
        )
      )::DECIMAL
      /
      NULLIF(
        COUNT(*) FILTER (
          WHERE c.created_at >= p.prev_window_start
            AND c.created_at <  p.prev_window_end
        ),
        0
      )
      * 100,
      2
    )
  END               AS pct_diff
FROM customers c
JOIN merchants m
  ON c.merchant_id = m.id
 AND m.deleted_at IS NULL
JOIN params p
  ON c.merchant_id = p.merchant_id
WHERE c.deleted_at IS NULL
;
