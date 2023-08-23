-- name: CreateUserSubscriptionMethods :one
-- This query inserts a new entry into the "user_subscription_payment_methods" table.
INSERT INTO "user_subscription_payment_methods" ("user_subscription_id", "payment_method_id")
VALUES ($1, $2) RETURNING "id","user_subscription_id","payment_method_id","status","created_at","updated_at";


-- name: UpdateUserSubscriptionMethods :one
-- This query updates the status of a subscription payment method in the "user_subscription_payment_methods" table.
UPDATE "user_subscription_payment_methods"
SET "status" = $1
WHERE "id" = $2 AND "deleted_at" IS NULL 
RETURNING "id","user_subscription_id","payment_method_id","status","created_at","updated_at";


-- name: GetusersubscriptionMethods :one
select "id","user_subscription_id","payment_method_id","status","created_at","updated_at"
from user_subscription_payment_methods where user_subscription_id=$1 and status=$2 and deleted_at is NULL;


-- name: UpdateActiveMethods :one
-- This query updates the status of a subscription payment method in the "user_subscription_payment_methods" table.
UPDATE "user_subscription_payment_methods"
SET "status" = 'PROCESSING_CANCEL'
WHERE id = $1
RETURNING "id","user_subscription_id","payment_method_id","status","created_at","updated_at";


-- name: GetActiveMethods :many
-- This query updates the status of a subscription payment method in the "user_subscription_payment_methods" table.
SELECT
id,
user_subscription_id,
payment_method_id,
status,
created_at,
updated_at
from "user_subscription_payment_methods"
WHERE user_subscription_id = $1 and status ='ACTIVE';