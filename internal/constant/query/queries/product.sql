-- name: CheckIfProductExist :one
select exists(
    select 1
from products
where LOWER('name')=LOWER($1) and  merchant_id=$2 and branch_id =$3 and deleted_at is null) AS product_exists;

-- name: CreateProduct :one
INSERT INTO "products" ("merchant_id","picture_url","amount","type","name", "description", "branch_id")
VALUES ($1, $2, $3, $4,$5,$6,$7) 
RETURNING *;

-- name: GetProductByID :one
SELECT
 p.id,
 p.name,
 p.branch_id,
 p.merchant_id,
 p.description,
 p.status,
 p.picture_url,
 p.amount,
 p.type,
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
where p.id =$1 and p.merchant_id=$2 and p.deleted_at IS NULL
GROUP BY p.id;

-- name: UpdateProduct :one
UPDATE "products" as us
SET
"name" = COALESCE(sqlc.narg('name'), name),
"status" = COALESCE(sqlc.narg('status'), status),
"description" = COALESCE(sqlc.narg('description'), description),
"upgrade_policy" = COALESCE(sqlc.narg('upgrade_policy'), upgrade_policy),
"picture_url" = COALESCE(sqlc.narg('picture_url'), picture_url),
"amount" = COALESCE(sqlc.narg('amount'), amount),
"type" = COALESCE(sqlc.narg('type'), picture_url),
"updated_at"=now()
WHERE id = $1 AND merchant_id = $2 AND deleted_at IS NULL
RETURNING *;

-- name: DeleteProduct :one
UPDATE "products" as us
SET
"deleted_at"=now()
WHERE id = $1
RETURNING *;
