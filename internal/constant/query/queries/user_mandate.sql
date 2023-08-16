-- name: CreateUserMandate :one
WITH ins AS (
  INSERT INTO "user_mandate" ("payment_method_id", "status")
  VALUES ($1, 'PENDING')
  ON CONFLICT ("payment_method_id", "status") WHERE "status" = 'Active' DO NOTHING
  RETURNING "id","payment_method_id","payer_ref_id","status","created_at","updated_at"
)
SELECT * FROM ins;

-- name: UpdateUserMandateStatus :one
UPDATE "user_mandate"
SET "status" = $1
WHERE "payment_method_id" = $2 AND "deleted_at" IS NULL 
RETURNING "id","payment_method_id","payer_ref_id","status","created_at","updated_at";
