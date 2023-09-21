-- name: CheckIfProductExist :one
select exists(
    select 1
from products
where LOWER('name')=LOWER($1) and  merchant_id=$2 and branch_id =$3 and deleted_at is null) AS product_exists;

-- name: CreateProduct :one
INSERT INTO "products" ("merchant_id", "name", "description", "branch_id")
VALUES ($1, $2, $3, $4) 
RETURNING id,merchant_id,name,description,branch_id,created_at,updated_at,status;

-- name: GetProductByID :one
SELECT
 p.id,
 p.name,
 p.branch_id,
 p.merchant_id,
 p.description,
 p.status,
 p.upgrade_policy,
 p.created_at,
 p.updated_at,
 json_agg(json_build_object(
					'id', pr.id, 
					'name',pr.name,
					'product_id',pr.product_id,
					'currency_id',pr.currency_id,
					'description',pr.description,
					'amount',pr.amount,
					'expiration',pr.expiration,
					'frequency',pr.frequency,
					'frequency_interval',pr.frequency_interval,
					'status',pr.status,
					'recurring_cycle',pr.recurring_cycle,
					'created_at',pr.created_at,
					'updated_at',pr.updated_at,
					'currency',json_build_object(
						'id', cu.id, 
						'name', cu.name, 
						'code', cu.code, 
						'status', cu.status, 
						'created_at',cu.created_at,
						'updated_at',cu.updated_at)	
					)) AS prices
from products p
LEFT JOIN prices pr on p.id=pr.product_id 
LEFT JOIN currencies cu on pr.currency_id=cu.id 
where p.id =$1 and p.deleted_at IS NULL
GROUP BY p.id;

-- name: UpdateProduct :one
UPDATE "products" as us
SET
"name" = COALESCE(sqlc.narg('name'), name),
"status" = COALESCE(sqlc.narg('status'), status),
"description" = COALESCE(sqlc.narg('description'), description),
"upgrade_policy" = COALESCE(sqlc.narg('upgrade_policy'), upgrade_policy),
"updated_at"=now()
WHERE id = $1 AND merchant_id = $2 AND deleted_at IS NULL
RETURNING 
id, 
name,
branch_id,
merchant_id,
description,
status,
upgrade_policy,
updated_at,
created_at;

-- name: DeleteProduct :one
UPDATE "products" as us
SET
"deleted_at"=now()
WHERE id = $1
RETURNING 
id, 
name,
branch_id,
merchant_id,
description,
status,
upgrade_policy,
updated_at,
created_at;
-- name: UpdateUserSubscriptionsToCancelling :exec
WITH prices_to_cancel AS (
  UPDATE prices
  SET deleted_at = now()
  WHERE $2=(
    SELECT p.merchant_id
    FROM products p
    WHERE p.id = $1  and p.deleted_at IS NULL
  )
  AND product_id =$1
  AND deleted_at IS NULL
  RETURNING id
),
subscriptions_to_cancel AS (
  UPDATE user_subscriptions
  SET "status" = 'CANCELLING'
  WHERE price_id IN (SELECT id FROM prices_to_cancel)
  AND status = 'ACTIVE'
  RETURNING id
)
UPDATE user_subscription_payment_methods
SET "status" = 'CANCELLING'
WHERE user_subscription_id IN (SELECT id FROM subscriptions_to_cancel) and status ='ACTIVE';