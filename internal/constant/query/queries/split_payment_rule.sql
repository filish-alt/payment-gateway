-- name: CreateSplitPaymentRule :one
INSERT into
    split_payment_rules(
        payment_intent_id,
        merchant_id,
        split_ratio,
        split_type
    )
values
($1, $2, $3, $4) RETURNING id,
    payment_intent_id,
    split_ratio,
    split_type,
    status,
    merchant_id,
    created_at,
    updated_at;


-- name: GetSplitGraphData :many
WITH time_periods AS (
  SELECT
    CASE 
      WHEN @group_by = 'DAY' THEN DATE_TRUNC('day', pi.created_at)
      WHEN @group_by = 'WEEK' THEN DATE_TRUNC('week', pi.created_at)
      WHEN @group_by = 'MONTH' THEN DATE_TRUNC('month', pi.created_at)
      WHEN @group_by = 'YEAR' THEN DATE_TRUNC('year', pi.created_at)
    END AS period,
    
    -- Calculate main earning for each row
    (pi.amount - COALESCE((
      SELECT SUM(pi.amount * spr.split_ratio)
      FROM split_payment_rules spr
      WHERE spr.payment_intent_id = pi.id
    ), 0))::DECIMAL AS main_earning

  FROM payment_intents pi
  WHERE 
    pi.status = 'SUCCEEDED'
    AND pi.split_bill = 'YES'
    AND pi.merchant_id = sqlc.arg(merchant_id)
    AND pi.created_at BETWEEN sqlc.arg(start_date) AND sqlc.arg(end_date)
)

SELECT
  period::TIMESTAMPTZ,
  COALESCE(SUM(main_earning), 0)::DECIMAL AS main_earning
FROM time_periods
GROUP BY period
ORDER BY period;




-- name: GetSplitComparisonSummary :one
WITH calculated AS (
  SELECT
    COALESCE(SUM(
      CASE 
        WHEN pi.created_at >= sqlc.arg(current_start_date) AND pi.created_at < sqlc.arg(current_end_date) THEN 
          (pi.amount - COALESCE((
            SELECT SUM(pi.amount * spr.split_ratio)
            FROM split_payment_rules spr
            WHERE spr.payment_intent_id = pi.id
              AND spr.merchant_id != sqlc.arg(merchant_id)
          ), 0))::DECIMAL 
        ELSE 0 
      END
    ), 0)::DECIMAL AS current_earning,
    
    COALESCE(SUM(
      CASE 
        WHEN pi.created_at >= sqlc.arg(previous_start_date) AND pi.created_at < sqlc.arg(previous_end_date) THEN 
          (pi.amount - COALESCE((
            SELECT SUM(pi.amount * spr.split_ratio)
            FROM split_payment_rules spr
            WHERE spr.payment_intent_id = pi.id
              AND spr.merchant_id != sqlc.arg(merchant_id)
          ), 0))::DECIMAL 
        ELSE 0 
      END
    ), 0)::DECIMAL AS previous_earning
  FROM payment_intents pi
  WHERE
    pi.status = 'SUCCEEDED'
    AND pi.split_bill = 'YES'
    AND pi.merchant_id = sqlc.arg(merchant_id)
)
SELECT
  current_earning,
  previous_earning,
  current_earning - previous_earning AS diff,
  COALESCE(
    CASE
      WHEN previous_earning = 0 THEN current_earning * 100
      ELSE ROUND(((current_earning - previous_earning)::DECIMAL / previous_earning) * 100, 2)
    END,
    0.0
  )::DECIMAL AS percent_growth
FROM calculated;




-- name: GetActiveSubMerchantsWithCount :many
SELECT
  pm.partner_id AS merchant_id,
  m.name,
  m.email,
  m.phone_number,
  m.merchant_name,
  COUNT(*) OVER () AS active_sub_merchants_count
FROM partner_merchants pm
JOIN merchants m ON pm.partner_id = m.id
WHERE
  pm.parent_id = $1
  AND pm.status = 'ACTIVE'
  AND pm.is_approved = 'YES';



   