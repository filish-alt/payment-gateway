-- name: CreateBillShare :one
INSERT INTO bill_shares (
    payer_id,
    note,
    payment_intent_id,
    share_type
) VALUES (
    $1, $2, $3, $4
) RETURNING *;

-- name: UpdateBillShare :one
UPDATE bill_shares 
SET 
    note = COALESCE($2, note),
    status = COALESCE(sqlc.narg('status'), status),
    updated_at = NOW()
WHERE id = $1 AND deleted_at IS NULL
RETURNING *;

-- name: DeleteBillShare :one
UPDATE bill_shares 
SET deleted_at = NOW(), updated_at = NOW()
WHERE id = $1 AND deleted_at IS NULL
RETURNING *;

-- name: CreateBillShareParticipant :one
INSERT INTO bill_share_participants (
    share_id,
    user_id,
    amount
) VALUES (
    $1, $2, $3
) RETURNING *;

-- name: UpdateBillShareParticipantStatus :one
UPDATE bill_share_participants 
SET 
    status = $2,
    reason = $3,
    paid_at = CASE WHEN $2 = 'PAID' THEN NOW() ELSE paid_at END,
    updated_at = NOW()
WHERE id = $1 AND deleted_at IS NULL
RETURNING *;

-- name: CheckBillShareCompletion :one
SELECT 
    bs.id,
    bs.status,
    COUNT(bsp.id) as total_participants,
    COUNT(CASE WHEN bsp.status = 'PAID' THEN 1 END) as completed_participants
FROM bill_shares bs
LEFT JOIN bill_share_participants bsp ON bs.id = bsp.share_id AND bsp.deleted_at IS NULL
WHERE bs.id = $1 AND bs.deleted_at IS NULL
GROUP BY bs.id, bs.status;
