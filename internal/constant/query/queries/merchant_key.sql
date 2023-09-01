-- name: CreateMerchantKey :one
INSERT INTO "merchant_keys" (token_id, merchant_id,webhook_secret) 
VALUES($1,$2,$3) 
RETURNING "id","token_id","webhook_secret","merchant_id","status","created_at";

-- name: GetMerchantKeyByMerchantID :one
select "id","token_id","webhook_secret","merchant_id","status","created_at"
from "merchant_keys" 
where "merchant_id" = $1 and deleted_at is null and "status" ='ACTIVE';
