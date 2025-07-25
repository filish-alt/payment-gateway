-- 2. ENUM: payment_reason
CREATE TYPE payment_reason AS ENUM (
    'WALLET_TOPUP',
    'BONUS',
    'ADMIN_CREDIT'
);

-- 3. Create topup_payment_intents table
CREATE TABLE topup_payment_intents (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    provider_id STRING NULL,
    user_id STRING NOT NULL, -- references users.sso_id
    amount DECIMAL NOT NULL,
    currency_id UUID NOT NULL,
    status payment_status NOT NULL DEFAULT 'PENDING',
    payment_reason payment_reason NOT NULL DEFAULT 'WALLET_TOPUP',
    reason_failed STRING NULL,
    payment_method_id UUID NOT NULL,
    extra JSON NULL,
    return_url STRING NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ NULL
);

-- 4. Foreign key: user_id → users.sso_id
ALTER TABLE topup_payment_intents
ADD CONSTRAINT fk_topup_user_id 
FOREIGN KEY (user_id) REFERENCES users(sso_id) ON DELETE CASCADE;

-- 5. Foreign key: currency_id → currencies(id)
ALTER TABLE topup_payment_intents
ADD CONSTRAINT fk_topup_currency_id 
FOREIGN KEY (currency_id) REFERENCES currencies(id) ON DELETE CASCADE;
-- 6. Foreign key: payment_method → payment_methods(id)
ALTER TABLE topup_payment_intents 
ADD CONSTRAINT topup_payment_method_fkey 
FOREIGN KEY (payment_method_id) REFERENCES payment_methods(id) ON DELETE CASCADE;