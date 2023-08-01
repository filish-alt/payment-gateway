-- Create 'users' table
CREATE TABLE IF NOT EXISTS "users" (
  "id" UUID PRIMARY KEY DEFAULT (gen_random_uuid()),
  "sso_id" UUID UNIQUE NOT NULL DEFAULT (gen_random_uuid()),
  "created_at" timestamptz DEFAULT (now()),
  "updated_at" timestamptz DEFAULT (now()),
  "deleted_at" timestamptz
);