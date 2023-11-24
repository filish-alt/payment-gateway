ALTER TABLE merchant_keys
DROP CONSTRAINT merchant_keys_merchant_id_fkey,
ADD CONSTRAINT merchant_keys_merchant_id_fkey
FOREIGN KEY (merchant_id)
REFERENCES merchants (id)
ON DELETE CASCADE;