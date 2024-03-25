-- name: GetCustomerByID :one
SELECT * from customers where id = $1;

-- name: CreateCustomer :one
INSERT INTO "customers" ("merchant_id", "phone_number", "full_name", "email")
VALUES ($1, $2, $3, $4) ON CONFLICT ("merchant_id", "phone_number") where deleted_at is null
DO  
UPDATE SET "full_name" =excluded.full_name,"email" =excluded.email
RETURNING *;

-- name: GetCustomerByPhoneNum :one
SELECT * from customers where phone_number = $1 and merchant_id=$2;