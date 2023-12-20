-- name: GetPaymentMethodByID :one
SELECT * from payment_methods where id =$1 and deleted_at is null;

-- name: CreatePaymentMethod :one
INSERT INTO "payment_methods" (
  "label",
  "name",
  "logo",
  "status",
  "web_support",
  "bill_support",
  "recurring_support",
  "payout_support",
  "require_payment_initiation",
  "require_account"
) VALUES (
  $1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
  RETURNING *;


-- name: UpdatePaymentMethod :one
UPDATE "payment_methods"
SET
  "label" = COALESCE(sqlc.narg('label'), label),
  "name" = COALESCE(sqlc.narg('name'), name),
  "logo" = COALESCE(sqlc.narg('logo'), logo),
  "status" = COALESCE(sqlc.narg('status'), status),
  "web_support" = COALESCE(sqlc.narg('web_support'), web_support),
  "bill_support" = COALESCE(sqlc.narg('bill_support'), bill_support),
  "recurring_support" = COALESCE(sqlc.narg('recurring_support'), recurring_support),
  "payout_support" = COALESCE(sqlc.narg('payout_support'), payout_support),
  "require_account" = COALESCE(sqlc.narg('require_account'), require_account),
  "require_payment_initiation" = COALESCE(sqlc.narg('require_payment_initiation'),require_payment_initiation),
  "updated_at"=now()
WHERE id = $1 and deleted_at is null
RETURNING *;

-- name: GetPaymentMethodDetail :one
SELECT 
  "id",
  "label",
  "name",
  "logo",
  "status",
  "web_support",
  "bill_support",
  "recurring_support",
  "payout_support",
  "require_payment_initiation",
  "require_account",
  "created_at",
  "updated_at"
  FROM payment_methods
  WHERE name=$1 AND deleted_at is NUll;