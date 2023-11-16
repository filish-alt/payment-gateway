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
    "bill_ref_no",
    "merchant_id"
  )
VALUES (
    $1,
    $2,
    $3,
    $4,
    $5,
    $6,
    $7,
    $8,
    $9,
    $10,
    $11,
    $12,
    $13,
    $14,
    $15,
    $16
  )
RETURNING *;
-- name: UpdatePaymentIntent :one
UPDATE "payment_intents"
SET "third_party_payment_id" = COALESCE(
    sqlc.narg('third_party_payment_id'),
    third_party_payment_id
  ),
  "user_subscription_method_id" = COALESCE(
    sqlc.narg('user_subscription_method_id'),
    user_subscription_method_id
  ),
  "payment_type" = COALESCE(sqlc.narg('payment_type'), payment_type),
  "amount" = COALESCE(sqlc.narg('amount'), amount),
  "reason_failed" = COALESCE(sqlc.narg('reason_failed'), reason_failed),
  "callback_url" = COALESCE(sqlc.narg('callback_url'), callback_url),
  "return_url" = COALESCE(sqlc.narg('return_url'), return_url),
  "branch_id" = COALESCE(sqlc.narg('branch_id'), branch_id),
  "status_code" = COALESCE(sqlc.narg('status_code'), status_code),
  "currency_id" = COALESCE(sqlc.narg('currency_id'), currency_id),
  "description" = COALESCE(sqlc.narg('description'), description),
  "extra" = COALESCE(sqlc.narg('extra'), extra),
  "customer_id" = COALESCE(sqlc.narg('customer_id'), customer_id),
  "split_bill" = COALESCE(sqlc.narg('split_bill'), split_bill),
  "bill_ref_no" = COALESCE(sqlc.narg('bill_ref_no'), bill_ref_no),
  "accounting_transaction_id" = COALESCE(
    sqlc.narg('accounting_transaction_id'),
    accounting_transaction_id
  ),
  "updated_at" = now()
WHERE id = $1
  and deleted_at is null
RETURNING *;

-- name: GetPaymentIntentDetail :one
SELECT 
  "p"."id",
  "p"."third_party_payment_id",
  "p"."user_subscription_method_id",
  "p"."payment_type",
  "p"."amount",
  "p"."status_code",
  "p"."reason_failed",
  "p"."currency_id",
  "p"."callback_url",
  "p"."return_url",
  "p"."branch_id",
  "p"."description",
  "p"."extra",
  "p"."customer_id",
  "p"."split_bill",
  "p"."bill_ref_no",
  "p"."created_at",
  "p"."merchant_id",
  "p"."updated_at",
  "p"."accounting_transaction_id",
  array_agg("t"."id")::text [] AS transaction_ids
FROM payment_intents p
  JOIN transactions t ON t.payment_id = p.id
WHERE p.id = $1
GROUP BY "p"."id",
  "p"."third_party_payment_id",
  "p"."user_subscription_method_id",
  "p"."payment_type",
  "p"."amount",
  "p"."status_code",
  "p"."reason_failed",
  "p"."currency_id",
  "p"."callback_url",
  "p"."return_url",
  "p"."branch_id",
  "p"."description",
  "p"."merchant_id",
  "p"."extra",
  "p"."customer_id",
  "p"."split_bill",
  "p"."bill_ref_no",
  "p"."created_at",
  "p"."updated_at",
  "p"."accounting_transaction_id";

-- name: GetPaymentIntentByID :one
SELECT 
  "pi"."id",
  "pi"."third_party_payment_id",
  "pi"."user_subscription_method_id",
  "pi"."payment_type",
  "pi"."amount",
  "pi"."status_code",
  "pi"."reason_failed",
  "pi"."currency_id",
  "pi"."callback_url",
  "pi"."return_url",
  "pi"."branch_id",
  "pi"."description",
  "pi"."extra",
  "pi"."split_bill",
  "pi"."bill_ref_no",
  "pi"."created_at",
  "pi"."merchant_id",
  "pi"."updated_at",
  "pi"."accounting_transaction_id",
  "cu"."id" AS customer_id,
  "cu"."full_name" AS customer_full_name,
  "cu"."merchant_id" AS merchant_id,
  "cu"."phone_number" AS customer_phone,
  "cu"."email" AS customer_email,
  "cu"."status" AS customer_status,
  "cu"."created_at" AS customer_created_at,
  "cu"."updated_at" AS customer_updated_at
FROM payment_intents pi
Join customers cu ON pi.customer_id=cu.id
where pi.id = $1 and (pi.merchant_id=sqlc.narg('merchant_id')::uuid OR sqlc.narg('merchant_id')::uuid is null);