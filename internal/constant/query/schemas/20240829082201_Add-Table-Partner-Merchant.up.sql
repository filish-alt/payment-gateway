CREATE TABLE IF NOT EXISTS partner_merchants (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    third_party_id VARCHAR NOT NULL,
    partner_id UUID NOT NULL,
    parent_id UUID NOT NULL,
    status status NOT NULL DEFAULT 'ACTIVE',
    amount_type amount_type NOT NULL DEFAULT 'FLAT',
    amount DECIMAL NOT NULL DEFAULT 0,
    payment_delay_interval interval NOT NULL DEFAULT '24:00:00',
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    FOREIGN KEY (partner_id) REFERENCES merchants(id),
    FOREIGN KEY (parent_id) REFERENCES merchants(id)
);

CREATE UNIQUE INDEX unique_third_party_id ON partner_merchants (third_party_id);
CREATE UNIQUE INDEX unique_partner_id_parent_id ON partner_merchants (partner_id, parent_id);

ALTER TABLE partner_merchants 
ADD CONSTRAINT fk_merchant_partner_id 
FOREIGN KEY (partner_id) REFERENCES merchants(id) ON DELETE CASCADE;

ALTER TABLE partner_merchants 
ADD CONSTRAINT fk_merchant_parent_id 
FOREIGN KEY (parent_id) REFERENCES merchants(id) ON DELETE CASCADE;