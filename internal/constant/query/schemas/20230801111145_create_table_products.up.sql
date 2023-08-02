-- Create 'product_and_services' table
CREATE TABLE IF NOT EXISTS "products" (
  "id" UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  "name" STRING,
  "branch_id" UUID,
  "business_id" UUID,
  "description" STRING,
  "status" status_bool NOT NULL DEFAULT 'YES',
  "created_at" timestamptz NOT NULL DEFAULT now(),
  "updated_at" timestamptz NOT NULL DEFAULT now(),
  "deleted_at" timestamptz,
  FOREIGN KEY ("business_id") REFERENCES "businesses" ("id"),
  FOREIGN KEY ("branch_id") REFERENCES "branches" ("id")
);
ALTER TABLE products ADD CONSTRAINT chk_branch_id_and_business_id CHECK ((branch_id is NOT NULL AND business_id IS NULL) OR (branch_id is NULL AND business_id IS NOT NULL));