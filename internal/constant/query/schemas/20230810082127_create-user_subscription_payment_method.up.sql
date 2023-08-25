CREATE TABLE "user_subscription_payment_methods" (
  "id" UUID PRIMARY KEY DEFAULT (gen_random_uuid()),
  "user_subscription_id" UUID NOT NULL,
  "payment_method_id" UUID NOT NULL,
  "status" subscription_status NOT NULL DEFAULT 'PENDING',
  "created_at" timestamptz NOT NULL DEFAULT (now()),
  "updated_at" timestamptz NOT NULL DEFAULT (now()),
  "deleted_at" timestamptz,
  FOREIGN KEY ("user_subscription_id") REFERENCES "user_subscriptions" ("id"),
  FOREIGN KEY ("payment_method_id") REFERENCES "payment_methods" ("id")
);
