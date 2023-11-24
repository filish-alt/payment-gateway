ALTER TABLE discount_codes
DROP CONSTRAINT discount_codes_merchant_id_fkey,
ADD CONSTRAINT discount_codes_merchant_id_fkey
FOREIGN KEY (merchant_id)
REFERENCES merchants (id)
ON DELETE CASCADE;