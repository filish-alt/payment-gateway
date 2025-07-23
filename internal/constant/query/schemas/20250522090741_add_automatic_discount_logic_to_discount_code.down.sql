-- 1. Drop the added is_automatic column
ALTER TABLE discount_codes
DROP COLUMN is_automatic;

-- 2. Restore the NOT NULL constraint on the code column
ALTER TABLE discount_codes
ALTER COLUMN code SET NOT NULL;
