ALTER TABLE customers
DROP CONSTRAINT customers_merchant_id_fkey,
ADD CONSTRAINT customers_merchant_id_fkey
FOREIGN KEY (merchant_id)
REFERENCES merchants (id)
ON DELETE CASCADE;