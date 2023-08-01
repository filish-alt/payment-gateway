
-- Create 'payment_methods' table
CREATE TABLE IF NOT EXISTS "payment_methods" (
  "id" UUID PRIMARY KEY DEFAULT (gen_random_uuid()),
  "label" STRING,
  "name" STRING,
  "logo" STRING,
  "status" status DEFAULT 'ACTIVE',
  "web_support" status_bool DEFAULT 'YES',
  "bill_support" status_bool DEFAULT 'YES',
  "recurring_support" status_bool DEFAULT 'YES',
  "payout_support" status_bool DEFAULT 'YES',
  
  "updated_at" timestamptz DEFAULT (now()),
  "created_at" timestamptz DEFAULT (now()),
  "deleted_at" timestamptz
);