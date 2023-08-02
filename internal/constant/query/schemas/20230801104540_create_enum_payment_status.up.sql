-- Create  ENUM string payment status
CREATE TYPE "payment_status" AS ENUM (
  'PENDING',
  'PROCESSING',
  'SUCCEEDED',
  'FAILED',
  'EXPIRED'
);