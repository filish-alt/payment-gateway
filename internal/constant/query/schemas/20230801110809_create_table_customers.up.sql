-- Create 'customers' table
CREATE TABLE  "customers" (
  "id" UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  "merchant_id" UUID NOT NULL,
  "full_name" STRING,
  "phone_number" STRING NOT NULL,
  "email" STRING,
  "status" status NOT NULL DEFAULT 'ACTIVE',
  "created_at" timestamptz NOT NULL DEFAULT now(),
  "updated_at" timestamptz NOT NULL DEFAULT now(),
  "deleted_at" timestamptz,
  FOREIGN KEY ("merchant_id") REFERENCES "merchants" ("id")
);
CREATE UNIQUE INDEX "unique_customer_merchant" on customers("merchant_id", "phone_number") where deleted_at is null;
