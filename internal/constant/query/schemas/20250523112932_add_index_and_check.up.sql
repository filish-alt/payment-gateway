CREATE UNIQUE INDEX unique_merchant_automatic_discount
ON discount_codes (is_automatic, merchant_id)
WHERE is_automatic = 'YES' AND deleted_at IS NULL;

ALTER TABLE discount_codes 
ADD CONSTRAINT check_merchant_automatic_discount 
CHECK (
    (is_automatic='YES' AND code IS NULL) OR 
    (is_automatic='NO' AND code IS NOT NULL)
);