-- Create 'product_and_services' table
CREATE TABLE IF NOT EXISTS "products" (
  "id" UUID PRIMARY KEY DEFAULT (gen_random_uuid()),
  "name" STRING,
  "branch_id" UUID,
  "business_id" UUID,
  "description" STRING,
  "status" status_bool NOT null DEFAULT 'YES',
  "created_at" timestamptz DEFAULT (now()),
  "updated_at" timestamptz DEFAULT (now()),
  "deleted_at" timestamptz,
  FOREIGN KEY ("business_id") REFERENCES "businesses" ("id"),
  FOREIGN KEY ("branch_id") REFERENCES "branches" ("id")
);