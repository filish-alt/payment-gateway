CREATE TYPE bill_share_type AS ENUM ('EQUAL', 'CUSTOM');

CREATE TYPE bill_share_status AS ENUM ('ACTIVE', 'COMPLETED', 'CANCELED');

ALTER TYPE payment_status ADD VALUE 'CANCELED';
ALTER TYPE payment_status ADD VALUE 'DECLINED';

CREATE TABLE bill_shares (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    payer_id STRING(255) NOT NULL,
    note TEXT,
    payment_intent_id UUID NULL,
    share_type bill_share_type NOT NULL DEFAULT 'EQUAL',
    status bill_share_status NOT NULL DEFAULT 'ACTIVE',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ,
    
    CONSTRAINT fk_bill_shares_payment_intent_id FOREIGN KEY (payment_intent_id) REFERENCES payment_intents(id)
);

CREATE TYPE bill_share_participant_status AS ENUM ('PENDING', 'PAID', 'DECLINED', 'PROCESSING');

CREATE TABLE bill_share_participants (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    share_id UUID NOT NULL,
    user_id STRING NOT NULL,
    amount DECIMAL NOT NULL CHECK (amount >= 0),
    reason STRING,
    status bill_share_participant_status NOT NULL DEFAULT 'PENDING',
    paid_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ,
    
    CONSTRAINT fk_bill_share_participants_share_id FOREIGN KEY (share_id) REFERENCES bill_shares(id) ON DELETE CASCADE,
    CONSTRAINT fk_bill_share_participants_user_id FOREIGN KEY (user_id) REFERENCES users(sso_id) ON DELETE CASCADE
);

-- Indexes for better performance
CREATE INDEX idx_bill_shares_payer_id ON bill_shares(payer_id);
CREATE INDEX idx_bill_shares_status ON bill_shares(status);
CREATE INDEX idx_bill_shares_created_at ON bill_shares(created_at);
CREATE INDEX idx_bill_shares_deleted_at ON bill_shares(deleted_at) WHERE deleted_at IS NULL;

CREATE INDEX idx_bill_share_participants_user_sso_id ON bill_share_participants(user_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_bill_share_participants_share_id ON bill_share_participants(share_id);
CREATE INDEX idx_bill_share_participants_status ON bill_share_participants(status);
CREATE INDEX idx_bill_share_participants_deleted_at ON bill_share_participants(deleted_at) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX idx_bill_share_participants_unique_user_per_share 
ON bill_share_participants(share_id, user_id) WHERE deleted_at IS NULL;
