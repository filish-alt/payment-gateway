CREATE TABLE qr_code_payment_channels (
	id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
	qr_code_id UUID NOT NULL,
	payment_channel_id UUID NOT NULL,
	created_at TIMESTAMPTZ NOT NULL DEFAULT now()::TIMESTAMPTZ,
	updated_at TIMESTAMPTZ NOT NULL DEFAULT now()::TIMESTAMPTZ,
	deleted_at TIMESTAMPTZ NULL,
	CONSTRAINT qr_code_payment_channels_qr_code_id_fkey FOREIGN KEY (qr_code_id) REFERENCES qr_codes(id) ON DELETE CASCADE,
	CONSTRAINT qr_code_payment_channels_payment_channel_id_fkey FOREIGN KEY (payment_channel_id) REFERENCES payment_methods(id) ON DELETE CASCADE
);

CREATE INDEX idx_qr_code_payment_channels_qr_code_id ON qr_code_payment_channels (qr_code_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_qr_code_payment_channels_payment_channel_id ON qr_code_payment_channels (payment_channel_id) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX qr_code_payment_channels_unique_active ON qr_code_payment_channels (qr_code_id ASC, payment_channel_id) WHERE deleted_at IS NULL;
