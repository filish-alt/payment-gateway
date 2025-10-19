CREATE TABLE qr_payment_tokens (
	id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
	qr_code_id UUID NOT NULL,
	token_hash VARCHAR(64) NOT NULL,
	jti VARCHAR(32) NOT NULL,
	expires_at TIMESTAMPTZ NOT NULL,
	used_at TIMESTAMPTZ NULL,
	is_used BOOLEAN NOT NULL DEFAULT false,
	created_at TIMESTAMPTZ NOT NULL DEFAULT now()::TIMESTAMPTZ,
	updated_at TIMESTAMPTZ NOT NULL DEFAULT now()::TIMESTAMPTZ,
	deleted_at TIMESTAMPTZ NULL,
	CONSTRAINT qr_payment_tokens_qr_code_id_fkey FOREIGN KEY (qr_code_id) REFERENCES qr_codes(id) ON DELETE CASCADE
);

CREATE UNIQUE INDEX qr_payment_tokens_token_hash_key ON qr_payment_tokens (token_hash);
CREATE UNIQUE INDEX qr_payment_tokens_jti_key ON qr_payment_tokens (jti);
CREATE INDEX idx_qr_payment_tokens_qr_code_id ON qr_payment_tokens (qr_code_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_qr_payment_tokens_token_hash ON qr_payment_tokens (token_hash) WHERE deleted_at IS NULL;
CREATE INDEX idx_qr_payment_tokens_jti ON qr_payment_tokens (jti) WHERE deleted_at IS NULL;
CREATE INDEX idx_qr_payment_tokens_expires_at ON qr_payment_tokens (expires_at) WHERE deleted_at IS NULL;
CREATE INDEX idx_qr_payment_tokens_expired_unused ON qr_payment_tokens (expires_at ASC, is_used) WHERE (deleted_at IS NULL) AND (is_used = false);
