-- name: CreateTopupPaymentIntent :one
INSERT INTO topup_payment_intents (
  provider_id,
  payment_method_id,
  user_id,
  amount,
  currency_id,
  status,
  payment_reason,
  extra,
  return_url
)
VALUES (
  $1, $2, $3, $4, $5, $6, $7, $8, $9
)
RETURNING *;
-- name: UpdateTopupPaymentIntent :one
UPDATE
  "topup_payment_intents"
SET
  "amount" = COALESCE(sqlc.narg('amount'), amount),
  "payment_reason" = COALESCE(sqlc.narg('payment_reason'), payment_reason),
  "payment_method_id" = COALESCE(sqlc.narg('payment_method_id'), payment_method_id),
  "status" = COALESCE(sqlc.narg('status'), status),
  "extra" = COALESCE(sqlc.narg('extra'), extra),
  "reason_failed" = COALESCE(sqlc.narg('reason_failed'), reason_failed),
  "provider_id" = COALESCE(sqlc.narg('provider_id'), provider_id),
  "updated_at" = NOW()
WHERE
  id = $1
  AND deleted_at IS NULL 
RETURNING *;
-- name: CheckTopupPaymentIntentExists :one
SELECT EXISTS (
  SELECT 1
  FROM topup_payment_intents
  WHERE id = $1
    AND deleted_at IS NULL
);
-- name: GetTopupPaymentIntentByID :one
SELECT *
FROM topup_payment_intents
WHERE id = $1 
  AND deleted_at IS NULL;

