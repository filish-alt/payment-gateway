-- name: CreatePaymentIntent :one
INSERT INTO "payment_intents" (
  "third_party_payment_id",
  "user_subscription_method_id",
  "payment_type",
  "amount",
  "status_code",
  "reason_failed",
  "currency_id",
  "callback_url",
  "return_url",
  "branch_id",
  "description",
  "extra",
  "customer_id",
  "split_bill",
  "bill_ref_no"
) VALUES (
  $1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15
)RETURNING *;

-- name: UpdatePaymentIntent :one
UPDATE "payment_intents" SET
"reason_failed" = COALESCE(sqlc.narg('reason_failed'), reason_failed),
"status_code" = COALESCE(sqlc.narg('status_code'), status_code),
"description" = COALESCE(sqlc.narg('description'), description),
"extra" = COALESCE(sqlc.narg('extra'), extra),
"updated_at" =now()
WHERE id = $1 and deleted_at is null
RETURNING *;