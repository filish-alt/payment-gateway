-- Add TOPUP value to payment_type enum
ALTER TYPE payment_type ADD VALUE 'TOPUP';

-- Add index for TOPUP payments
CREATE INDEX idx_payment_intents_topup_payer ON payment_intents(payer_user_id) WHERE deleted_at IS NULL AND payment_type = 'TOPUP';
