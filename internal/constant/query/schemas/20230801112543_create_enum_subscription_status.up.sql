-- Create  ENUM string subscription status
CREATE TYPE   "subscription_status" AS ENUM (
  'PENDING',
  'CANCELED',
  'EXPIRED',
  'ACTIVE',
  'PROCESSING',
  'FAILED',
  'CANCELLING',
  'PASSDUE'
);