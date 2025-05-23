ALTER TABLE discount_codes
ALTER COLUMN code DROP NOT NULL;

ALTER TABLE discount_codes
ADD COLUMN is_automatic status_bool NOT NULL DEFAULT 'NO';

CREATE UNIQUE INDEX unique_merchant_automatic_discount
ON discount_codes (is_automatic, merchant_id)
WHERE is_automatic = 'YES' AND deleted_at IS NULL;

ALTER TABLE discount_codes 
ADD CONSTRAINT check_merchant_automatic_discount 
CHECK (
    (is_automatic='YES' AND code IS NULL) OR 
    (is_automatic='NO' AND code IS NOT NULL)
);