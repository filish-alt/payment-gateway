-- name: CreateMerchantKey :one
INSERT INTO "merchant_keys" (token_id, merchant_id,webhook_secret) 
VALUES($1,$2,$3) 
RETURNING "id","token_id","webhook_secret","merchant_id","status","created_at";

-- name: GetMerchantKeyByMerchantID :one
select mk.id,
mk.token_id,
mk.webhook_secret,
mk.status,
mk.created_at,
m.id as merchant_id,
m.name as merchant_name,
m.status as merchant_status,
m.email as merchant_email,
m.phone_number as merchant_phone_number,
m.address as merchant_address,
m.merchant_name as merchant_merchant_name,
m.payment_method_list as payment_method_list,
m.logo as merchant_logo,
m.recurring as merchant_recurring,
m.return_url as merchant_return_url,
m.callback_url as merchant_callback_url,
m.service_fee as merchant_service_fee,
m.created_at as merchant_created_at,
m.updated_at as merchant_updated_at,
m.wallet_id as merchant_wallet_id
from merchant_keys mk
JOIN merchants m on m.id=mk.merchant_id
where mk.merchant_id = $1 and m.deleted_at is null and mk.deleted_at is null and mk.status ='ACTIVE';

-- name: InActiveMerchantkey :exec
    UPDATE merchant_keys mk set 
    status='INACTIVE'
    where mk.merchant_id=$1 and mk.deleted_at is null and mk.status='ACTIVE';

-- name: DeleteMerchantKey :one
    UPDATE merchant_keys set
    "status" = 'INACTIVE',
    "deleted_at" = NOW()
    WHERE merchant_id = $1 AND id = $2 AND deleted_at IS NULL     
    RETURNING "status";

-- name: DeleteMerchantPaymentKey :one
    UPDATE merchant_payment_keys set
    "status" = 'INACTIVE',
    "deleted_at" = NOW()
    WHERE merchant_id = $1 AND id = $2 AND deleted_at IS NULL     
    RETURNING "status";    
