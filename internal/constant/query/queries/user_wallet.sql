-- name: CreateTopupPaymentIntent :one
INSERT INTO topup_payment_intents (
  third_party_payment_id,
  user_id,
  amount,
  currency_id,
  status,
  payment_reason,
  extra,
  return_url
)
VALUES (
  $1, $2, $3, $4, $5, $6, $7, $8
)
RETURNING *;
-- name: UpdateTopupPaymentIntent :one
UPDATE
  "topup_payment_intents"
SET
  "amount" = COALESCE(sqlc.narg('amount'), amount),
  "payment_reason" = COALESCE(sqlc.narg('payment_reason'), payment_reason),
  "status" = COALESCE(sqlc.narg('status'), status),
  "extra" = COALESCE(sqlc.narg('extra'), extra),
  "reason_failed" = COALESCE(sqlc.narg('reason_failed'), reason_failed),
  "third_party_payment_id" = COALESCE(sqlc.narg('third_party_payment_id'), third_party_payment_id),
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

