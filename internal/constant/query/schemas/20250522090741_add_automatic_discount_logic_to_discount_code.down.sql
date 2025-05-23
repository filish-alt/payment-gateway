-- 1. Drop the CHECK constraint
ALTER TABLE discount_codes 
DROP CONSTRAINT check_discount_type_logic;

-- 2. Drop the partial unique index
DROP INDEX IF EXISTS unique_merchant_automatic_discount;

-- 3. Drop the added is_automatic column
ALTER TABLE discount_codes
DROP COLUMN is_automatic;

-- 4. Restore the NOT NULL constraint on the code column
ALTER TABLE discount_codes
ALTER COLUMN code SET NOT NULL;
