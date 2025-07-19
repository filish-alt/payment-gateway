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
