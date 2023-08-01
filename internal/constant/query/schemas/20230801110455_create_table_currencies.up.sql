
-- Create 'currency' table
CREATE TABLE IF NOT EXISTS "currencies" (
  "id" UUID PRIMARY KEY DEFAULT (gen_random_uuid()),
  "name" STRING,
  "code" STRING,
  "status" status DEFAULT 'ACTIVE',
  "created_at" timestamptz DEFAULT (now()),
  "updated_at" timestamptz DEFAULT (now()),
  "deleted_at" timestamptz
);