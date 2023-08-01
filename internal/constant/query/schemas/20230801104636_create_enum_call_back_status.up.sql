-- Create  ENUM string call back status
CREATE TYPE IF NOT EXISTS  "call_back_status" AS ENUM (
  'PROCESSING',
  'SUCCEEDED',
  'FAILED'
);