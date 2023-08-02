-- Create 'merchants' table
CREATE TABLE IF NOT EXISTS "merchants" (
  "id" UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  "name" STRING NOT NULL,
  "email" STRING NOT NULL,
  "phone_number" STRING NOT NULL,
  "address" STRING NOT NULL,
  "merchant_name" STRING,
  "license_document" STRING,
  "license_number" STRING,
  "tin_number" STRING,
  "secret" STRING,
  "logo" STRING,
  "recurring" STRING,
  "detail" STRING,
  "return_url" STRING,
  "call_back_url" STRING,
  
  "status" status NOT NULL DEFAULT 'PENDING',
  "created_at" timestamptz NOT NULL DEFAULT now(),
  "updated_at" timestamptz NOT NULL DEFAULT now(),
  "deleted_at" timestamptz
);
