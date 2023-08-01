-- Create 'call_backs' table
CREATE TABLE IF NOT EXISTS "call_backs" (
  "id" UUID PRIMARY KEY DEFAULT (gen_random_uuid()),
  "trials" INT8,
  "status" call_back_status default 'PROCESSING',
  "url" STRING,
  "call_back_action" STRING,
  "payment_intent_id" UUID,
  "created_at" timestamptz DEFAULT (now()),
  "updated_at" timestamptz DEFAULT (now()),
  "deleted_at" timestamptz,
  FOREIGN KEY ("payment_intent_id") REFERENCES "payment_intents" ("id")
);