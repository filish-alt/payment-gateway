-- Create 'user_subscriptions' table
CREATE TABLE "user_subscriptions" (
  "id" UUID PRIMARY KEY DEFAULT (gen_random_uuid()),
  "customer_id" UUID NOT NULL,
  "price_id" UUID NOT NULL,
  "status" subscription_status NOT NULL DEFAULT 'PENDING',
  "last_paid" timestamptz,
  "next_payment_expected" timestamptz,
  "total_cycles_paid" INT8,
  "remark" STRING,
  "processor_initiated" status_bool,
  "trial_start" timestamp,
  "trial_end" timestamp,
  "current_period_start" timestamp,
  "current_period_end" timestamp,
  "cancelled_at" timestamp,
  "third_party_id" varchar not null,
  "cancel_at_period_end" status_bool DEFAULT 'NO',
  "require_payment_initiation" status_bool,
  "created_at" timestamptz NOT NULL DEFAULT (now()),
  "updated_at" timestamptz NOT NULL DEFAULT (now()),
  "deleted_at" timestamptz,
  FOREIGN KEY ("price_id") REFERENCES "prices" ("id"),
  FOREIGN KEY ("customer_id") REFERENCES "customers" ("id")
);

CREATE UNIQUE INDEX "user_subscriptions_unique_customer_price" on user_subscriptions ("customer_id", "price_id") where status='PENDING' or (status='ACTIVE'and cancel_at_period_end = 'NO');
