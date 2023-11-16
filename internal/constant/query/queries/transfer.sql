-- name: CreateTransfer :one
INSERT INTO transfers(
    "recipient_account",
    "recipient_name",
    "transfer_amount",
    "payment_reference",
    "bank_identifier",
    "transfer_source",
    "return_url",
    "call_back_url",
    "extra",
    "merchant_id"
)
values (
    $1,$2,$3,$4,$5,$6,$7,$8,$9,$10
)
RETURNING id,
created_at,
updated_at,
status,
recipient_account,
recipient_name,
transfer_amount,
payment_reference,
bank_identifier,
transfer_source,
call_back_url,
return_url,
extra,
merchant_id,
provider_trans_id,
remark,
transaction_id,
reason_failed;


-- name: GetTransferRequest :one
select id,
created_at,
updated_at,
status,
recipient_account,
recipient_name,
transfer_amount,
payment_reference,
bank_identifier,
transfer_source,
call_back_url,
return_url,
extra,
merchant_id,
transaction_id,
reason_failed,
provider_trans_id,
remark from transfers where id=$1 and deleted_at is null and merchant_id=COALESCE(sqlc.narg('merchant_id'),merchant_id);


-- name: UpdateTransfer :one
update transfers set 
status=coalesce(sqlc.narg('status'),status),
transaction_id=coalesce(sqlc.narg('transaction_id'),transaction_id),
reason_failed=coalesce(sqlc.narg('reason_failed'),reason_failed),
provider_trans_id = COALESCE(sqlc.narg('provider_trans_id'), provider_trans_id),
remark = COALESCE(sqlc.narg('remark'), remark)
where id=$1 and deleted_at is null
RETURNING id,
created_at,
updated_at,
status,
recipient_account,
recipient_name,
transfer_amount,
payment_reference,
bank_identifier,
transfer_source,
call_back_url,
return_url,
extra,
merchant_id,
transaction_id,
reason_failed,
provider_trans_id,
remark;