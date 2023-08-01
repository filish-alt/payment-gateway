-- Create 'customers' table
CREATE TABLE IF NOT EXISTS "customers" (
  "id" UUID PRIMARY KEY DEFAULT (gen_random_uuid()),
  "business_id" UUID NOT NULL,
  "full_name" STRING NOT NULL DEFAULT (''),
  "phone_number" STRING,
  "email" STRING,
  "status" status DEFAULT 'ACTIVE',
  "created_at" timestamptz DEFAULT (now()),
  "updated_at" timestamptz DEFAULT (now()),
  "deleted_at" timestamptz,
  FOREIGN KEY ("business_id") REFERENCES "businesses" ("id")
);