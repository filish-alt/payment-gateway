-- Create 'merchant_bank_accounts' table
CREATE TABLE  "merchant_bank_accounts" (
  "id" UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  "merchant_id" UUID NOT NULL,
  "account_number" STRING NOT NULL,
  "status" status NOT NULL DEFAULT 'ACTIVE',
  "default_account" status_bool NOT NULL DEFAULT 'NO',
  "bank_id" UUID  NOT NULL,
  "created_at" timestamptz NOT NULL DEFAULT now(),
  "updated_at" timestamptz NOT NULL DEFAULT now(),
  "deleted_at" timestamptz,
  FOREIGN KEY ("bank_id") REFERENCES "payment_methods" ("id"),
  FOREIGN KEY ("merchant_id") REFERENCES "merchants" ("id")
);