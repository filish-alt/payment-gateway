-- Create 'mandate' table
CREATE TABLE "user_mandate" (
  "id" UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  "payment_method_id" UUID NOT NULL,
  "payer_ref_id" UUID NOT NULL DEFAULT gen_random_uuid() UNIQUE,
  "status" subscription_status NOT NULL DEFAULT 'PENDING',
  "payment_provider_mandate_id" String,
  "created_at" timestamptz NOT NULL DEFAULT now(),
  "updated_at" timestamptz NOT NULL DEFAULT now(),
  "deleted_at" timestamptz,
  FOREIGN KEY ("payment_method_id") REFERENCES "user_subscription_payment_methods" ("id")
);

