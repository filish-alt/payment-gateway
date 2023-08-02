
-- Create 'branches' table
CREATE TABLE IF NOT EXISTS "branches" (
  "id" UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  "business_id" UUID NOT NULL,
  "merchant_branch_code" STRING NOT NULL,
  "name" STRING,
  "phone" STRING,
  "address" STRING,
  "status" status NOT NULL DEFAULT 'ACTIVE',
  "email" STRING,
  "website" STRING,
  "is_default" status_bool NOT NULL DEFAULT 'NO',
  "created_at" timestamptz NOT NULL DEFAULT now(),
  "updated_at" timestamptz NOT NULL DEFAULT now(),
  "deleted_at" timestamptz,
  FOREIGN KEY ("business_id") REFERENCES "businesses" ("id")
);