-- Create 'prices' table
CREATE TABLE IF NOT EXISTS "prices" (
  "id" UUID PRIMARY KEY DEFAULT (gen_random_uuid()),
  "name" STRING NOT NULL,
  "product_id" UUID,
  "currency_id" UUID,
  "description" STRING,
  "amount" DECIMAL,
  "expiration" timestamptz,
  "frequency" frequency NOT NULL DEFAULT 'MONTH',
  "status" status DEFAULT 'ACTIVE',
  "recurring_cycle" INT8,
  "created_at" timestamptz DEFAULT (now()),
  "updated_at" timestamptz DEFAULT (now()),
  "deleted_at" timestamptz,
  FOREIGN KEY ("currency_id") REFERENCES "currencies" ("id"),
  FOREIGN KEY ("product_id") REFERENCES "products" ("id")
);