ALTER TABLE branches
DROP CONSTRAINT branches_merchant_id_fkey,
ADD CONSTRAINT branches_merchant_id_fkey
FOREIGN KEY (merchant_id)
REFERENCES merchants (id)
ON DELETE CASCADE;