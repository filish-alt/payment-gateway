-- Create 'customers' table
CREATE TABLE IF NOT EXISTS "customers" (
  "id" UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  "business_id" UUID NOT NULL,
  "full_name" STRING NOT NULL DEFAULT (''),
  "phone_number" STRING NOT NULL,
  "email" STRING,
  "status" status NOT NULL DEFAULT 'ACTIVE',
  "created_at" timestamptz NOT NULL DEFAULT now(),
  "updated_at" timestamptz NOT NULL DEFAULT now(),
  "deleted_at" timestamptz,
  FOREIGN KEY ("business_id") REFERENCES "businesses" ("id")
);