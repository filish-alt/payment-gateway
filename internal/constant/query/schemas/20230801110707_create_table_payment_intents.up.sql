
-- Create 'payment_intents' table
CREATE TABLE IF NOT EXISTS "payment_intents" (
  "id" UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  "third_party_payment_id" STRING,
  "user_subscription_id" UUID,
  "payment_type" STRING NOT NULL,
  "amount" DECIMAL NOT NULL,
  "status_code" STRING,
  "reason_failed" STRING,
  "currency_id" UUID NOT NULL,
  "call_back_url" STRING,
  "return_url" STRING,
  "branch_id" UUID,
  "description" STRING,
  "extra" JSON,
  "customer_phone" STRING NOT NULL,
  "status" payment_status NOT NULL DEFAULT 'PENDING',
  "split_bill" status_bool NOT NULL DEFAULT 'NO',
  "bill_ref_no" STRING,
  "created_at" timestamptz NOT NULL DEFAULT now(),
  "updated_at" timestamptz NOT NULL DEFAULT now(),
  "deleted_at" timestamptz,
  "expire_at" timestamptz,
  FOREIGN KEY ("branch_id") REFERENCES "branches" ("id"),
  FOREIGN KEY ("currency_id") REFERENCES "currencies" ("id")
);
