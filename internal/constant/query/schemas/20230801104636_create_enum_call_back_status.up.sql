-- Create  ENUM string call_back_statuses
CREATE TYPE "call_back_statuses" AS ENUM (
  'PROCESSING',
  'SUCCEEDED',
  'FAILED'
);