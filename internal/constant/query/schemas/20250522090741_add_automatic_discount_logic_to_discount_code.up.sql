ALTER TABLE discount_codes
ALTER COLUMN code DROP NOT NULL;

ALTER TABLE discount_codes
ADD COLUMN is_automatic status_bool NOT NULL DEFAULT 'NO';