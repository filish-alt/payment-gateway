CREATE TABLE bill_share_participants (
	id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
	share_id UUID NOT NULL,
	user_id TEXT NOT NULL,
	amount DECIMAL NOT NULL,
	reason TEXT NULL,
	status bill_share_participant_status NOT NULL DEFAULT 'PENDING'::bill_share_participant_status,
	paid_at TIMESTAMPTZ NULL,
	created_at TIMESTAMPTZ NOT NULL DEFAULT now()::TIMESTAMPTZ,
	updated_at TIMESTAMPTZ NOT NULL DEFAULT now()::TIMESTAMPTZ,
	deleted_at TIMESTAMPTZ NULL,
	CONSTRAINT fk_bill_share_participants_share_id FOREIGN KEY (share_id) REFERENCES bill_shares(id) ON DELETE CASCADE,
	CONSTRAINT fk_bill_share_participants_user_id FOREIGN KEY (user_id) REFERENCES users(sso_id) ON DELETE CASCADE,
	CONSTRAINT check_amount CHECK (amount >= 0::DECIMAL)
);

CREATE INDEX idx_bill_share_participants_user_sso_id ON bill_share_participants (user_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_bill_share_participants_share_id ON bill_share_participants (share_id);
CREATE INDEX idx_bill_share_participants_status ON bill_share_participants (status);
CREATE INDEX idx_bill_share_participants_deleted_at ON bill_share_participants (deleted_at) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX idx_bill_share_participants_unique_user_per_share ON bill_share_participants (share_id ASC, user_id) WHERE deleted_at IS NULL;
