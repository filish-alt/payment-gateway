-- name: CreatePaymentProvider :one
INSERT INTO  
"payment_provider_configs"(
    "merchant_id",
    "payment_method_id",
    "config"
    ) 
VALUES($1,$2,$3) 
RETURNING *;
-- name: CheckMerchantProviderConfig :one
select * from "payment_provider_configs" 
where merchant_id=$1
and payment_method_id=$2
and status='ACTIVE';
