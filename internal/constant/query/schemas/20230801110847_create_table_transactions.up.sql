-- Create 'transactions' table
CREATE TABLE IF NOT EXISTS "transactions" (
  "id" UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  "provider_trans_id" STRING,
  "amount" STRING NOT NULL DEFAULT (''),
  "payment_id" UUID NOT NULL,
  "customer_id" UUID NOT NULL,
  "payment_method" UUID NOT NULL,
  "trans_time" STRING NOT NULL,
  "status" payment_status NOT NULL default 'PENDING',
  "created_at" timestamptz NOT NULL DEFAULT now(),
  "updated_at" timestamptz NOT NULL DEFAULT now(),
  "deleted_at" timestamptz,
  FOREIGN KEY ("payment_method") REFERENCES "payment_methods" ("id"),
  FOREIGN KEY ("customer_id") REFERENCES "customers" ("id"),
  FOREIGN KEY ("payment_id") REFERENCES "payment_intents" ("id")
);