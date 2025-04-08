-- name: CreatePartnerMerchant :one
INSERT INTO partner_merchants (
    third_party_id, partner_id, parent_id, amount_type, amount, payment_delay_interval
) VALUES (
    $1, $2, $3, $4, $5, $6
)
ON CONFLICT (partner_id, parent_id,third_party_id) DO UPDATE SET
    third_party_id = EXCLUDED.third_party_id,
    payment_delay_interval = EXCLUDED.payment_delay_interval,
    updated_at = NOW()
RETURNING 
    id, third_party_id, partner_id, parent_id, status, amount_type, amount, payment_delay_interval::string, created_at, updated_at, is_approved;

-- name: GetPartnerMerchantByPartnerAndParent :one
SELECT 
    id, third_party_id, partner_id, parent_id, status, amount_type, amount, payment_delay_interval::string, created_at, updated_at, is_approved
FROM 
    partner_merchants
WHERE 
    partner_id = $1 AND parent_id = $2 AND deleted_at IS NULL;

-- name: UpdateIsApproved :exec
UPDATE partner_merchants
SET is_approved = $1::status_bool
WHERE id = $2::uuid AND deleted_at IS NULL;

-- name: GetPartnershipByIDAndPartnerID :one
SELECT id, third_party_id, partner_id, parent_id, status, amount_type, amount, payment_delay_interval::string, created_at, updated_at, is_approved
FROM partner_merchants
WHERE id = $1 AND partner_id = $2 AND deleted_at IS NULL;