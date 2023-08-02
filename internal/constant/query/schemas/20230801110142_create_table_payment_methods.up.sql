
-- Create 'payment_methods' table
CREATE TABLE IF NOT EXISTS "payment_methods" (
  "id" UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  "label" STRING NOT NULL,
  "name" STRING NOT NULL,
  "logo" STRING NOT NULL,
  "status" status NOT NULL DEFAULT 'ACTIVE',
  "web_support" status_bool NOT NULL DEFAULT 'YES',
  "bill_support" status_bool NOT NULL DEFAULT 'YES',
  "recurring_support" status_bool NOT NULL DEFAULT 'YES',
  "payout_support" status_bool NOT NULL DEFAULT 'YES',
  
  "updated_at" timestamptz NOT NULL DEFAULT now(),
  "created_at" timestamptz NOT NULL DEFAULT now(),
  "deleted_at" timestamptz
);