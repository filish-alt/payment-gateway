CREATE TYPE "transfer_source" AS ENUM (
  'INTERNAL',
  'EXTERNAL'
);

CREATE TABLE "transfers" (
    "id" UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    "recipient_name" STRING NOT NULL,
    "recipient_account" STRING NOT NULL,
    "transfer_amount" decimal NOT NULL,
    "payment_reference" STRING NOT NULL,
    "transfer_source" transfer_source NOT NULL DEFAULT 'EXTERNAL',
    "bank_identifier" UUID NOT NULL,
    "extra" json,
    "return_url" STRING NOT NULL,
    "merchant_id" UUID NOT NULL,
    "callback_url" STRING NOT NULL,
    "status" status NOT NULL DEFAULT 'PENDING',
    "created_at" timestamptz NOT NULL DEFAULT now(),
    "updated_at" timestamptz NOT NULL DEFAULT now(),
    "deleted_at" timestamptz,
    FOREIGN KEY ("bank_identifier") REFERENCES "payment_methods" ("id"),
    FOREIGN KEY ("merchant_id") REFERENCES "merchants" ("id")
);