-- Add P2P value to payment_type enum
ALTER TYPE payment_type ADD VALUE 'P2P';

-- Make merchant_id and customer_id nullable for P2P payments
ALTER TABLE payment_intents ALTER COLUMN merchant_id DROP NOT NULL;
ALTER TABLE payment_intents ALTER COLUMN customer_id DROP NOT NULL;
ALTER TABLE payment_intents ALTER COLUMN callback_url DROP NOT NULL;
ALTER TABLE payment_intents ALTER COLUMN return_url DROP NOT NULL;
ALTER TABLE payment_intents ALTER COLUMN third_party_payment_id DROP NOT NULL;

-- Add P2P specific fields to payment_intents table
ALTER TABLE payment_intents ADD COLUMN payer_user_id STRING NULL; 
ALTER TABLE payment_intents ADD COLUMN participant_user_id STRING NULL; 
ALTER TABLE payment_intents ADD COLUMN bill_share_id UUID NULL; 
ALTER TABLE payment_intents ADD COLUMN participant_id UUID NULL; 

-- Add foreign key constraints for P2P fields
ALTER TABLE payment_intents
ADD CONSTRAINT fk_payment_intents_payer_user_id 
FOREIGN KEY (payer_user_id) REFERENCES users(sso_id) ON DELETE CASCADE;

ALTER TABLE payment_intents
ADD CONSTRAINT fk_payment_intents_participant_user_id 
FOREIGN KEY (participant_user_id) REFERENCES users(sso_id) ON DELETE CASCADE;

ALTER TABLE payment_intents
ADD CONSTRAINT fk_payment_intents_bill_share_id 
FOREIGN KEY (bill_share_id) REFERENCES bill_shares(id) ON DELETE SET NULL;

ALTER TABLE payment_intents
ADD CONSTRAINT fk_payment_intents_participant_id 
FOREIGN KEY (participant_id) REFERENCES bill_share_participants(id) ON DELETE SET NULL;

-- Add check constraint to ensure proper data for different payment types
ALTER TABLE payment_intents ADD CONSTRAINT chk_payment_type_fields 
CHECK (
    (payment_type = 'P2P' AND payer_user_id IS NOT NULL AND participant_user_id IS NOT NULL) OR
    (payment_type = 'TOPUP' AND payer_user_id IS NOT NULL) OR
    (payment_type NOT IN ('P2P', 'TOPUP') AND merchant_id IS NOT NULL AND customer_id IS NOT NULL)
);

ALTER TABLE payment_intents ADD CONSTRAINT chk_payment_request 
CHECK (
    payment_type != 'P2P' OR participant_user_id IS DISTINCT FROM payer_user_id
);

-- Add indexes for P2P queries
CREATE INDEX idx_payment_intents_payer_user_id ON payment_intents(payer_user_id) WHERE deleted_at IS NULL AND payment_type = 'P2P';
CREATE INDEX idx_payment_intents_participant_user_id ON payment_intents(participant_user_id) WHERE deleted_at IS NULL AND payment_type = 'P2P';
CREATE INDEX idx_payment_intents_bill_share_id ON payment_intents(bill_share_id) WHERE deleted_at IS NULL;
