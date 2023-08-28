-- Create 'product' table
CREATE TABLE  "products" (
  "id" UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  "name" STRING,
  "branch_id" UUID,
  "merchant_id" UUID NOT NULL,
  "description" STRING,
  "status" status NOT NULL DEFAULT 'ACTIVE',
  "upgrade_policy" upgrade_policy NOT NULL DEFAULT 'OVERWRITE',
  "created_at" timestamptz NOT NULL DEFAULT now(),
  "updated_at" timestamptz NOT NULL DEFAULT now(),
  "deleted_at" timestamptz,
  FOREIGN KEY ("merchant_id") REFERENCES "merchants" ("id"),
  FOREIGN KEY ("branch_id") REFERENCES "branches" ("id")
);
