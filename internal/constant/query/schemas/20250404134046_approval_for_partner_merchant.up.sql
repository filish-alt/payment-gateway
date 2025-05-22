ALTER TABLE partner_merchants ADD COLUMN is_approved status_bool NOT NULL DEFAULT 'NO';
ALTER TABLE partner_merchants ADD COLUMN deleted_at TIMESTAMPTZ NULL;