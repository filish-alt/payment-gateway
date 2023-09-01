-- name: CreateMerchantkEY :one
INSERT INTO "merchant_key" (token_id, merchant_id,webhook_secret) 
VALUES($1,$2,$3) 
RETURNING "id","token_id","webhook_secret","merchant_id","status","created_at";

-- name: UpdateMerchantKey :one
UPDATE "merchant_key"
SET
  "status" = $1,
  "deleted_at"=$2,
  "updated_at"=now()
WHERE "merchant_id" = $3 and deleted_at is null and "status" ="ACTIVE"
RETURNING "id","token_id","webhook_secret","merchant_id","status","created_at";

-- name: GetMerchantKeyByMerchantID :one
select "id","token_id","webhook_secret","merchant_id","status","created_at"
from "merchant_key" 
where "merchant_id" = $1 and deleted_at is null and "status" ="ACTIVE";
