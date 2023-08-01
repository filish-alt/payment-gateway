-- Create 'businesses' table
CREATE TABLE IF NOT EXISTS "businesses" (
  "id" UUID PRIMARY KEY DEFAULT (gen_random_uuid()),
  "name" STRING NOT NULL,
  "email" STRING NOT NULL,
  "phone_number" STRING NOT NULL,
  "address" STRING NOT NULL,
  "business_name" STRING,
  "license_document" STRING,
  "license_number" STRING,
  "tin_number" STRING,
  "secret" STRING,
  "logo" STRING,
  "unit_amount" DECIMAL,
  "recurring" STRING,
  "detail" STRING,
  "return_url" STRING,
  "call_back_url" STRING,
  "commission" STRING,
  
  "status" status DEFAULT 'PENDING',
  "created_at" timestamptz,
  "updated_at" timestamptz,
  "deleted_at" timestamptz
);
