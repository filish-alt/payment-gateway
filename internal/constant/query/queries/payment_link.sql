
-- name: CreatePaymentLink :one
INSERT INTO payment_links (id, merchant_id, title, expires_at, status,max_usage, total_amount)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING *;

-- name: GetPaymentLinkByID :one
SELECT * FROM payment_links WHERE id = $1;

-- name: ListActivePaymentLinksByMerchant :many
SELECT * FROM payment_links
WHERE merchant_id = $1 AND status = 'ACTIVE' AND (expires_at IS NULL OR expires_at > now());
