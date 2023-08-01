-- Create 'transactions' table
CREATE TABLE IF NOT EXISTS "transactions" (
  "id" UUID PRIMARY KEY DEFAULT (gen_random_uuid()),
  "provider_trans_id" STRING,
  "amount" STRING NOT NULL DEFAULT (''),
  "payment_id" UUID,
  "customer_id" UUID,
  "payment_method" UUID,
  "trans_time" STRING,
  "status" payment_status default 'PENDING',
  "created_at" timestamptz DEFAULT (now()),
  "updated_at" timestamptz DEFAULT (now()),
  "deleted_at" timestamptz,
  FOREIGN KEY ("payment_method") REFERENCES "payment_methods" ("id"),
  FOREIGN KEY ("customer_id") REFERENCES "customers" ("id"),
  FOREIGN KEY ("payment_id") REFERENCES "payment_intents" ("id")
);