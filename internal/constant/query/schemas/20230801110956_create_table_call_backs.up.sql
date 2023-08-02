-- Create 'call_backs' table
CREATE TABLE IF NOT EXISTS "call_backs" (
  "id" UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  "trials" INT8 NOT NULL,
  "status" call_back_status NOT NULL default 'PROCESSING',
  "url" STRING,
  "call_back_action" STRING,
  "payment_intent_id" UUID NOT NULL,
  "created_at" timestamptz NOT NULL DEFAULT now(),
  "updated_at" timestamptz NOT NULL DEFAULT now(),
  "deleted_at" timestamptz,
  FOREIGN KEY ("payment_intent_id") REFERENCES "payment_intents" ("id")
);