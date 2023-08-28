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
SELECT "id","name","branch_id","merchant_id","description","status","upgrade_policy","created_at","updated_at"
from products where "id"=$1 and deleted_at IS NULL;
