-- Create 'users' table
CREATE TABLE  "users" (
  "id" UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  "status" status NOT NULL DEFAULT 'ACTIVE',
  "sso_id" string UNIQUE NOT NULL,
  "created_at" timestamptz NOT NULL DEFAULT now(),
  "updated_at" timestamptz NOT NULL DEFAULT now(),
  "deleted_at" timestamptz
);