-- Create  ENUM string call back status
CREATE TYPE "call_back_status" AS ENUM (
  'PROCESSING',
  'SUCCEEDED',
  'FAILED'
);