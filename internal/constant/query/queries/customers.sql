-- name: GetCustomerByID :one
SELECT * from customers where id = $1;

-- name: CreateCustomer :one
INSERT INTO "customers" ("merchant_id", "phone_number", "full_name", "email")
VALUES ($1, $2, $3, $4) ON CONFLICT ("merchant_id", "phone_number") 
DO  
UPDATE SET "merchant_id" = excluded."merchant_id"
RETURNING *;