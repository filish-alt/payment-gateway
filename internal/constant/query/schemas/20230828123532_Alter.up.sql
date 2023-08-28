ALTER TABLE payment_methods
    ADD COLUMN "require_payment_initiation" status_bool NOT NULL DEFAULT 'YES';