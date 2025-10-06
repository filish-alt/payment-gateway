CREATE INDEX idx_payment_intents_created_at
    ON payment_intents (created_at DESC)
    WHERE deleted_at IS NULL;

-- for filtering deleted + type + sorting
CREATE INDEX idx_payment_intents_active_type_created
    ON payment_intents (payment_type, created_at DESC)
    WHERE deleted_at IS NULL;

-- for customer-based lookup
CREATE INDEX idx_payment_intents_customer
    ON payment_intents (customer_id)
    WHERE deleted_at IS NULL;

-- for payer/participant joins
CREATE INDEX idx_payment_intents_payer
    ON payment_intents (payer_user_id)
    WHERE deleted_at IS NULL;

CREATE INDEX idx_payment_intents_participant
    ON payment_intents (participant_user_id)
    WHERE deleted_at IS NULL;