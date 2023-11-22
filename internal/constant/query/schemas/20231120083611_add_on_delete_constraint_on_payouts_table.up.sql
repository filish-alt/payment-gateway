ALTER TABLE payouts
DROP CONSTRAINT payouts_paid_to_fkey,
ADD CONSTRAINT payouts_paid_to_fkey
FOREIGN KEY (paid_to)
REFERENCES merchant_bank_accounts (id)
ON DELETE CASCADE;