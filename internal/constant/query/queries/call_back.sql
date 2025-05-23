-- name: CreateCallback :one
INSERT INTO call_backs (
        merchant_id,
        transaction_id,
        payment_type,
        payment_provider,
        trials,
        status,
        url,
        method,
        call_back_action,
        source,
        payment_intent_id,
        user_subscription_id,
        created_at,
        locked
    )
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
RETURNING "id",
    "merchant_id",
    "transaction_id",
    "payment_type",
    "payment_provider",
    "trials",
    "status",
    "url",
    "method",
    "call_back_action",
    "source",
    "payment_intent_id",
    "user_subscription_id",
    "locked",
    "created_at";
-- name: UpdateCallBack :one
UPDATE call_backs
set status = COALESCE(sqlc.narg('status'), status),
    trials = COALESCE(sqlc.narg('trials'), trials),
    reason_failed = CASE 
        WHEN sqlc.narg('status') = 'SUCCEEDED' THEN NULL 
        ELSE COALESCE(sqlc.narg('reason_failed'), reason_failed)
    END,  
    last_response_code = COALESCE(sqlc.narg('last_response_code'), last_response_code),
    next_retry_at = COALESCE(sqlc.narg('next_retry_at'), next_retry_at),
    updated_at = now(),
    locked = COALESCE(sqlc.narg('locked'), locked),
    trigger_count = COALESCE(sqlc.narg('trigger_count'), trigger_count)

where id = $1
RETURNING "id",
    "merchant_id",
    "transaction_id",
    "payment_type",
    "payment_provider",
    "trials",
    "status",
    "url",
    "method",
    "call_back_action",
    "source",
    "payment_intent_id",
    "user_subscription_id",
    "reason_failed",
    "last_response_code",
    "next_retry_at",
    "created_at",
    "locked",
    "updated_at",
    "trigger_count";
-- name: GetCallBackByID :one 
select id,
    merchant_id,
    transaction_id,
    payment_type,
    payment_provider,
    trials,
    status,
    url,
    method,
    call_back_action,
    payment_intent_id,
    user_subscription_id,
    reason_failed,
    last_response_code,
    next_retry_at,
    created_at,
    updated_at,
    source,
    locked,
    trigger_count
from call_backs
where id = $1
    or payment_intent_id = $2
    or user_subscription_id = $3;


-- name: GetFailedCallBacks :many
SELECT
    id,
    merchant_id,
    transaction_id,
    payment_type,
    payment_provider,
    trials,
    status,
    url,
    method,
    call_back_action,
    payment_intent_id,
    user_subscription_id,
    reason_failed,
    last_response_code,
    next_retry_at,
    created_at,
    updated_at,
    source,
    locked,
    trigger_count
FROM
    call_backs
WHERE 
    status = 'FAILED';

-- name: CreateCallbackHistory :one
INSERT INTO "callback_history" (
    "callback_id",
    "status",
    "response_code",
    "retry_count",
    "reason_failed",
    "next_retry_at"
)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING "id",
    "callback_id",
    "status",
    "response_code",
    "retry_count",
    "reason_failed",
    "next_retry_at",
    "created_at",
    "updated_at";

-- name: GetLastCallbackHistory :one
SELECT *
FROM callback_history
WHERE callback_id = $1 AND deleted_at IS NULL
ORDER BY created_at DESC
LIMIT 1;

