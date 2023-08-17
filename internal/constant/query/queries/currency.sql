-- name: GetProductByID :one
SELECT "id","name","branch_id","merchant_id","description","status","upgrade_policy","created_at","updated_at"
from products where "id"=$1 and deleted_at IS NULL;