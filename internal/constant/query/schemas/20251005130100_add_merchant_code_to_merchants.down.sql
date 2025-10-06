-- Drop merchant_code unique index and column
DROP INDEX IF EXISTS merchants_merchant_code_key;
ALTER TABLE merchants DROP COLUMN IF EXISTS merchant_code;