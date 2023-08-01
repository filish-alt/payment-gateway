-- Create  ENUM string payment status
CREATE TYPE IF NOT EXISTS  "payment_status" AS ENUM (
  'PENDING',
  'PROCESSING',
  'SUCCEEDED',
  'FAILED',
  'EXPIRED'
);