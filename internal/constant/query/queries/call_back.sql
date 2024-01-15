-- name: CreateCallback :one
INSERT INTO call_backs (
        trials,
        status,
        url,
        call_back_action,
        source,
        payment_intent_id,
        user_subscription_id,
        created_at,
        locked
    )
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
RETURNING "id",
    "trials",
    "status",
    "url",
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
    reason_failed = COALESCE(sqlc.narg('reason_failed'), reason_failed),
    updated_at = now(),
    locked = COALESCE(sqlc.narg('locked'), locked)
where id = $1
RETURNING "id",
    "trials",
    "status",
    "url",
    "call_back_action",
    "source",
    "payment_intent_id",
    "user_subscription_id",
    "created_at",
    "locked",
    "updated_at";
-- name: GetCallBackByID :one 
select id,
    trials,
    status,
    url,
    call_back_action,
    payment_intent_id,
    user_subscription_id,
    created_at,
    updated_at,
    source,
    locked
from call_backs
where id = $1
    or payment_intent_id = $2
    or user_subscription_id = $3;


-- name: GetFailedCallBacks :many
SELECT
    id,
    trials,
    status,
    url,
    call_back_action,
    payment_intent_id,
    user_subscription_id,
    created_at,
    updated_at,
    source,
    locked
FROM
    call_backs
WHERE
    status = 'FAILED'
    AND locked = 'NO'
    AND updated_at < NOW() - trials * INTERVAL '1 minute';

