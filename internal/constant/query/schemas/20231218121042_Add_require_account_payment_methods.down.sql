-- Remove the foreign key constraint
ALTER TABLE payment_methods
DROP COLUMN 'require_account';