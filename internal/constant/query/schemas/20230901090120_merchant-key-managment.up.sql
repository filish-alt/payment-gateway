-- Create 'mandate' table
CREATE TABLE "merchant_key" (
  "id" UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  "token_id" UUID NOT NULL,
  "webhook_secret" UUID NOT NULL,
  "merchant_id" UUID NOT NULL,
  "status" status NOT NULL DEFAULT 'ACTIVE',
  "created_at" timestamptz NOT NULL DEFAULT now(),
  "updated_at" timestamptz NOT NULL DEFAULT now(),
  "deleted_at" timestamptz,
  FOREIGN KEY ("merchant_id") REFERENCES "merchants" ("id"),
  CONSTRAINT "un_webhook_secret" UNIQUE ("webhook_secret"),
  CONSTRAINT "un_token_id" UNIQUE ("token_id")
);
CREATE UNIQUE INDEX merchant_key_unique_active_status
ON "merchant_key" (merchant_id, status)
WHERE (status = 'ACTIVE');