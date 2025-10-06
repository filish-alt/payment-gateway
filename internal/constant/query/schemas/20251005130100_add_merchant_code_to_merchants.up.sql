ALTER TABLE merchants ADD COLUMN IF NOT EXISTS merchant_code VARCHAR(255);
CREATE UNIQUE INDEX IF NOT EXISTS merchants_merchant_code_key
  ON merchants(merchant_code) WHERE deleted_at IS NULL;