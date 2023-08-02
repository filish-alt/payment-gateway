-- Create 'business_bank_accounts' table
CREATE TABLE IF NOT EXISTS "business_bank_accounts" (
  "id" UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  "business_id" UUID NOT NULL,
  "account_number" STRING  NOT NULL,
  "status" status NOT NULL DEFAULT 'ACTIVE',
  "bank_id" UUID  NOT NULL,
  "created_at" timestamptz NOT NULL DEFAULT now(),
  "updated_at" timestamptz NOT NULL DEFAULT now(),
  "deleted_at" timestamptz,
  FOREIGN KEY ("business_id") REFERENCES "businesses" ("id")
);