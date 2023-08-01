
-- Create 'branches' table
CREATE TABLE IF NOT EXISTS "branches" (
  "id" UUID PRIMARY KEY DEFAULT (gen_random_uuid()),
  "business_id" UUID NOT NULL,
  "merchant_branch_code" STRING NOT NULL,
  "name" STRING,
  "phone" STRING,
  "address" STRING,
  "status" status DEFAULT 'ACTIVE',
  "email" STRING,
  "website" STRING,
  "is_default" status_bool,
  "created_at" timestamptz DEFAULT (now()),
  "updated_at" timestamptz DEFAULT (now()),
  "deleted_at" timestamptz,
  FOREIGN KEY ("business_id") REFERENCES "businesses" ("id")
);