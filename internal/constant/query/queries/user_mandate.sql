-- name: CreateUserMandate :one
WITH ins AS (
  INSERT INTO "user_mandate" ("payment_method_id", "status")
  VALUES ($1, 'PENDING')
  RETURNING "id","payment_method_id","payer_ref_id","status","created_at","updated_at"
)
SELECT * FROM ins;

-- name: UpdateUserMandateStatus :one
UPDATE "user_mandate"
SET "status" = $1
WHERE "id" = $2 AND "deleted_at" IS NULL 
RETURNING "id","payment_method_id","payer_ref_id","status","created_at","updated_at";
-- name: GetuserMandateByID :one
select "id","payment_method_id","payer_ref_id","status","created_at","updated_at"
from "user_mandate" where "id" = $1 and deleted_at is NULL;