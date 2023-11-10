-- name: CreateCustomerAccount :one
INSERT INTO "customer_account_numbers" ("customer_id", "payment_method_id", "account_number")
VALUES ($1, $2, $3) ON CONFLICT ("customer_id", "payment_method_id", "account_number") where deleted_at is null
DO  
UPDATE SET "customer_id" =excluded.customer_id,"payment_method_id" =excluded.payment_method_id,"account_number" =excluded.account_number
RETURNING *;