-- Create 'merchant_bank_accounts' table
CREATE TABLE IF NOT EXISTS "merchant_bank_accounts" (
  "id" UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  "merchant_id" UUID NOT NULL,
  "account_number" STRING  NOT NULL,
  "status" status NOT NULL DEFAULT 'ACTIVE',
  "bank_id" UUID  NOT NULL,
  "created_at" timestamptz NOT NULL DEFAULT now(),
  "updated_at" timestamptz NOT NULL DEFAULT now(),
  "deleted_at" timestamptz,
  FOREIGN KEY ("merchant_id") REFERENCES "merchants" ("id")
);