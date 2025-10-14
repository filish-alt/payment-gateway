-- name: CreatePaymentRequest :one
INSERT INTO payment_requests (
    requester_id, 
    payer_id, 
    amount, 
    currency_id, 
    note,
    expires_at
) VALUES (
    $1, $2, $3, $4, $5, $6
) RETURNING *;

-- name: GetPaymentRequestByID :one
SELECT * 
FROM payment_requests 
WHERE id = $1 AND deleted_at IS NULL;

-- name: SoftDeletePaymentRequest :one
UPDATE payment_requests 
SET deleted_at = NOW(), updated_at = NOW()
WHERE id = $1 AND deleted_at IS NULL
RETURNING *;

-- name: AcceptPaymentRequest :one
UPDATE payment_requests 
SET 
    status = 'ACCEPTED', 
    updated_at = NOW()
WHERE id = $1 AND status = 'PENDING' AND deleted_at IS NULL
RETURNING *;

-- name: DeclinePaymentRequest :one
UPDATE payment_requests 
SET 
    status = 'DECLINED', 
    decline_reason = $2,
    updated_at = NOW()
WHERE id = $1 AND status = 'PENDING' AND deleted_at IS NULL
RETURNING *;

-- name: CancelPaymentRequest :one
UPDATE payment_requests 
SET 
    status = 'CANCELED', 
    cancel_reason = $2,
    updated_at = NOW()
WHERE id = $1 AND status = 'PENDING' AND deleted_at IS NULL
RETURNING *;

-- name: ExpirePaymentRequests :exec
UPDATE payment_requests 
SET status = 'EXPIRED', updated_at = NOW()
WHERE expires_at < NOW() AND status = 'PENDING' AND deleted_at IS NULL;

-- name: UpdatePaymentRequestStatus :one
UPDATE payment_requests 
SET 
    status = $2, 
    updated_at = NOW()
WHERE id = $1 AND deleted_at IS NULL
RETURNING *;

-- name: GetPaymentRequestWithDetails :one
SELECT 
    pr.id, pr.requester_id, pr.payer_id, pr.amount, pr.currency_id, 
    pr.note, pr.status, pr.expires_at, pr.created_at, pr.updated_at, pr.deleted_at,
    c.code as currency_code,
    c.name as currency_name
FROM payment_requests pr
JOIN currencies c ON pr.currency_id = c.id
WHERE pr.id = $1 AND pr.deleted_at IS NULL;
