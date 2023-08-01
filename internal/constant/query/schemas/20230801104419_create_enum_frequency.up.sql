-- Create  ENUM string frequencies
CREATE TYPE IF NOT EXISTS  "frequency" AS ENUM (
  'DAY',
  'WEEK',
  'MONTH',
  'YEAR'
);