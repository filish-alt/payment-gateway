-- Create table for tracking QR payment tokens to prevent reuse
CREATE TABLE qr_payment_tokens (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    qr_code_id UUID NOT NULL,
    token_hash VARCHAR(64) NOT NULL UNIQUE,
    jti VARCHAR(32) NOT NULL UNIQUE, -- JWT ID for token uniqueness
    expires_at TIMESTAMPTZ NOT NULL,
    used_at TIMESTAMPTZ NULL,
    is_used BOOLEAN NOT NULL DEFAULT false,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ NULL,
    
    CONSTRAINT qr_payment_tokens_qr_code_id_fkey 
        FOREIGN KEY (qr_code_id) REFERENCES qr_codes (id) ON DELETE CASCADE
);

-- Indexes for performance and security
CREATE INDEX idx_qr_payment_tokens_qr_code_id ON qr_payment_tokens(qr_code_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_qr_payment_tokens_token_hash ON qr_payment_tokens(token_hash) WHERE deleted_at IS NULL;
CREATE INDEX idx_qr_payment_tokens_jti ON qr_payment_tokens(jti) WHERE deleted_at IS NULL;
CREATE INDEX idx_qr_payment_tokens_expires_at ON qr_payment_tokens(expires_at) WHERE deleted_at IS NULL;

-- Composite index for cleanup and security checks
CREATE INDEX idx_qr_payment_tokens_expired_unused ON qr_payment_tokens(expires_at, is_used) 
    WHERE deleted_at IS NULL AND is_used = false;
