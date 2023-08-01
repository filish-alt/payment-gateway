-- Create 'business_bank_accounts' table
CREATE TABLE IF NOT EXISTS "business_bank_accounts" (
  "id" UUID PRIMARY KEY DEFAULT (gen_random_uuid()),
  "business_id" UUID NOT NULL,
  "account_number" STRING,
  "status" status DEFAULT 'ACTIVE',
  "bank_id" UUID,
  "created_at" timestamptz,
  "updated_at" timestamptz,
  "deleted_at" timestamptz,
  FOREIGN KEY ("business_id") REFERENCES "businesses" ("id")
);