-- Create  ENUM upgrade_policy
CREATE TYPE  "upgrade_policy" AS ENUM (
  'CANCELED',
  'OVERWRITE',
  'ADDED'
);