-- Create 'prices' table
CREATE TABLE  "prices" (
  "id" UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  "name" STRING NOT NULL,
  "product_id" UUID NOT NULL,
  "currency_id" UUID NOT NULL,
  "description" STRING,
  "amount" DECIMAL,
  "expiration" timestamptz,
  "frequency" frequency NOT NULL DEFAULT 'MONTH',
  "status" status NOT NULL DEFAULT 'ACTIVE',
  "recurring_cycle" INT8,
  "frequency_interval" INT8,
  "created_at" timestamptz NOT NULL DEFAULT now(),
  "updated_at" timestamptz NOT NULL DEFAULT now(),
  "deleted_at" timestamptz,
  FOREIGN KEY ("currency_id") REFERENCES "currencies" ("id"),
  FOREIGN KEY ("product_id") REFERENCES "products" ("id")
);