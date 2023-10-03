-- name: CreatePayOut :one
INSERT INTO payouts (
                paid_to,
                amount,
                call_back_url
            )
VALUES ($1, $2, $3)
RETURNING 
    id,
    paid_to,
    amount,
    remark,
    status,
    provider_trans_id,
    reason_failed,
    call_back_url,
    created_at,
    transaction_id,
    updated_at;


-- name: UpdatePayOut :one
update payouts
set 
    "reason_failed" = COALESCE(sqlc.narg('reason_failed'), reason_failed),
    "status" = COALESCE(sqlc.narg('status'), status),
    "provider_trans_id" = COALESCE(sqlc.narg('provider_trans_id'), provider_trans_id),
    "transaction_id" = COALESCE(sqlc.narg('transaction_id'), transaction_id),
    "remark" = COALESCE(sqlc.narg('remark'), remark)
where id=$1 and deleted_at is null
RETURNING
    id,
    paid_to,
    amount,
    status,
    remark,
    call_back_url,
    provider_trans_id,
    transaction_id,
    reason_failed,
    created_at,
    updated_at;

-- name: GetPayOut :one
select 
    id,
    paid_to,
    amount,
    status,
    provider_trans_id,
    call_back_url,
    remark,
    reason_failed,
    transaction_id,
    created_at,
    updated_at 
from payouts where id =$1 and deleted_at is null;