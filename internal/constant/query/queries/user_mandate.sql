-- name: CreateUserMandate :one
  INSERT INTO "user_mandate" ("payment_method_id","payment_provider_mandate_id", "status")
  VALUES ($1,$2,  COALESCE(sqlc.narg('status')::subscription_status, 'PENDING'))
  RETURNING "id","payment_method_id","payer_ref_id","status","payment_provider_mandate_id","created_at","updated_at";

-- name: UpdateUserMandateStatus :one
UPDATE "user_mandate"
SET
"status" = COALESCE(sqlc.narg('status'), status),
"payment_provider_mandate_id" = COALESCE(sqlc.narg('payment_provider_mandate_id'), payment_provider_mandate_id),
"updated_at"=now()
WHERE "id" = $1 AND "deleted_at" IS NULL 
RETURNING "id","payment_method_id","payer_ref_id","status","payment_provider_mandate_id","created_at","updated_at";
-- name: GetuserMandateByID :one
select "id","payment_method_id","payer_ref_id","status","payment_provider_mandate_id","created_at","updated_at"
from "user_mandate" where "id" = $1 and deleted_at is NULL;

-- name: GetUSerMandateBySubscriptionPaymentMethodID :one
select 
    um.id,
    um.payment_method_id,
    um.payer_ref_id,
    um.status,
    um.payment_provider_mandate_id,
    um.created_at,
    um.updated_at
from user_mandate um 
where um.payment_method_id=$1 AND um.deleted_at is NULL;

-- name: GetExpiredMandates :many
SELECT 
us.status as user_subscription_status,
uspm.status as user_subscription_payment_method_status,
uspm.payment_method_id as provider_id,
uspm.id as user_subscription_payment_method_id,
um.*,
customers.merchant_id,
customers.phone_number
FROM user_mandate um
JOIN user_subscription_payment_methods uspm on um.payment_method_id = uspm.id
JOIN user_subscriptions us ON uspm.user_subscription_id = us.id
JOIN customers ON us.customer_id = customers.id
WHERE um.deleted_at IS NULL
AND uspm.deleted_at IS NULL
AND us.deleted_at IS NULL
AND customers.deleted_at IS NULL
AND us.status = 'EXPIRED'
AND um.status = 'ACTIVE';
