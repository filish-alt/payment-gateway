CREATE TABLE partner_merchants (
	id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
	third_party_id VARCHAR NOT NULL,
	partner_id UUID NOT NULL,
	parent_id UUID NOT NULL,
	status status NOT NULL DEFAULT 'ACTIVE'::status,
	amount_type amount_type NOT NULL DEFAULT 'FLAT'::amount_type,
	amount DECIMAL NOT NULL DEFAULT 0::DECIMAL,
	payment_delay_interval INTERVAL NOT NULL DEFAULT '24:00:00'::INTERVAL,
	created_at TIMESTAMP NOT NULL DEFAULT now()::TIMESTAMP,
	updated_at TIMESTAMP NOT NULL DEFAULT now()::TIMESTAMP,
	is_approved status_bool NOT NULL DEFAULT 'NO'::status_bool,
	deleted_at TIMESTAMPTZ NULL,
	CONSTRAINT partner_merchants_partner_id_fkey FOREIGN KEY (partner_id) REFERENCES merchants(id),
	CONSTRAINT partner_merchants_parent_id_fkey FOREIGN KEY (parent_id) REFERENCES merchants(id),
	CONSTRAINT fk_merchant_partner_id FOREIGN KEY (partner_id) REFERENCES merchants(id) ON DELETE CASCADE,
	CONSTRAINT fk_merchant_parent_id FOREIGN KEY (parent_id) REFERENCES merchants(id) ON DELETE CASCADE
);

CREATE UNIQUE INDEX unique_partner_id_parent_id_third_party_id ON partner_merchants (partner_id ASC, parent_id ASC, third_party_id);

