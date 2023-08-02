
-- Create 'call_back_status' table
CREATE TABLE IF NOT EXISTS "call_back_statuses" (
  "id" UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  "error" STRING,
  "status" status_bool NOT NULL default 'YES',
  "call_back_id" UUID NOT NULL,
  "created_at" timestamptz NOT NULL DEFAULT now(),
  "updated_at" timestamptz NOT NULL DEFAULT now(),
  "deleted_at" timestamptz,
   FOREIGN KEY ("call_back_id") REFERENCES "call_backs" ("id")
);