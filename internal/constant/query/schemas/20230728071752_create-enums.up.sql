-- Create ENUM boolean status
CREATE TYPE IF NOT EXISTS "status_bool" AS ENUM (
  'YES',
  'NO'
);

-- Create  ENUM string frequencies
CREATE TYPE IF NOT EXISTS  "frequency" AS ENUM (
  'DAY',
  'WEEK',
  'MONTH',
  'YEAR'
);

-- Create  ENUM string payment status
CREATE TYPE IF NOT EXISTS  "payment_status" AS ENUM (
  'PENDING',
  'PROCESSING',
  'SUCCEEDED',
  'FAILED',
  'EXPIRED'
);

-- Create  ENUM string call back status
CREATE TYPE IF NOT EXISTS  "call_back_status" AS ENUM (
  'PROCESSING',
  'SUCCEEDED',
  'FAILED'
);

-- Create  ENUM string discount type
CREATE TYPE IF NOT EXISTS  "discount_type" AS ENUM (
  'PERCENT',
  'FLAT'
);