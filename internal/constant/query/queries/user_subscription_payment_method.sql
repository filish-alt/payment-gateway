-- name: CreateUserSubscriptionMethods :one
INSERT INTO "user_subscription_payment_methods" ("status","user_subscription_id", "payment_method_id")
VALUES ($1,$2, $3)
RETURNING "id",
    "user_subscription_id",
    "payment_method_id",
    "status",
    "total_cycles_paid",
    "created_at",
    "updated_at";

-- name: UpdateUserSubscriptionMethods :one
UPDATE "user_subscription_payment_methods" as uspm
SET
"status" = COALESCE(sqlc.narg('status'), status),
"reason_failed" = COALESCE(sqlc.narg('reason_failed'), reason_failed),
"total_cycles_paid" = COALESCE(sqlc.narg('total_cycles_paid'), total_cycles_paid),
"updated_at"=now()
WHERE "id" = $1
    AND "deleted_at" IS NULL
RETURNING 
    "id",
    "user_subscription_id",
    "payment_method_id",
    "status",
    "total_cycles_paid",
    "created_at",
    "updated_at";
-- name: GetusersubscriptionMethods :one
select "id",
    "user_subscription_id",
    "payment_method_id",
    "status",
    "total_cycles_paid",
    "created_at",
    "updated_at"
from user_subscription_payment_methods
where user_subscription_id = $1
    and status = $2
    and deleted_at is NULL;
-- name: GetUserSubscriptionPaymentMethodByID :one
select "id",
    "user_subscription_id",
    "payment_method_id",
    "status",
    "total_cycles_paid",
    "created_at",
    "updated_at"
from user_subscription_payment_methods
where id = $1
    and deleted_at is NULL;

-- name: CheckExistedUSPMToday :one
SELECT EXISTS (
    SELECT 1 FROM
    user_subscription_payment_methods uspm
    WHERE uspm.user_subscription_id=$1
    AND DATE_TRUNC('day', created_at) = DATE_TRUNC('day', now())
    AND deleted_at is null
) AS exists;