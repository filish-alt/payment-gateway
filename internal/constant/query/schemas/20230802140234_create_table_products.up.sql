-- Create 'product' table
CREATE TABLE  "products" (
  "id" UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  "name" STRING,
  "branch_id" UUID,
  "merchant_id" UUID,
  "description" STRING,
  "status" status_bool NOT NULL DEFAULT 'YES',
  "upgrade_policy" upgrade_policy NOT NULL DEFAULT 'OVERWRITE',
  "created_at" timestamptz NOT NULL DEFAULT now(),
  "updated_at" timestamptz NOT NULL DEFAULT now(),
  "deleted_at" timestamptz,
  FOREIGN KEY ("merchant_id") REFERENCES "merchants" ("id"),
  FOREIGN KEY ("branch_id") REFERENCES "branches" ("id")
);
ALTER TABLE products ADD CONSTRAINT chk_branch_id_and_merchant_id CHECK ((branch_id is NOT NULL AND merchant_id IS NULL) OR (branch_id is NULL AND merchant_id IS NOT NULL));