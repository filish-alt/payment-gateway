-- name: CreateWalletTransfer :one
INSERT INTO wallet_transfers (
    from_merchant_id, to_merchant_id, amount, amount_type, description, actual_transfer_amount,reference_key
) VALUES (
    $1, $2, $3, $4, $5, $6,$7
)
RETURNING 
    id, from_merchant_id, to_merchant_id, amount, amount_type, description, actual_transfer_amount, status, created_at, updated_at,transaction_id,reference_key;


-- name: UpdateWalletTransfer :one
UPDATE wallet_transfers
SET "status" = COALESCE(sqlc.narg('status'), status),
"transaction_id" = COALESCE(sqlc.narg('transaction_id'), transaction_id), updated_at = NOW()
WHERE id = $1
RETURNING 
    id, from_merchant_id, to_merchant_id, amount, amount_type, description, actual_transfer_amount, status, created_at, updated_at,transaction_id,reference_key;

