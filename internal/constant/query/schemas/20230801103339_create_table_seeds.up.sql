-- Create 'seeds' table
CREATE TABLE IF NOT EXISTS "seeds" (
     name STRING NULL,
    "created_at" timestamptz NOT NULL DEFAULT now()
 );