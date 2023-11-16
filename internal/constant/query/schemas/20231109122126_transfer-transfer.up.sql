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
    "call_back_url" STRING NOT NULL,
    "reason_failed" STRING,
    "transaction_id" UUID,
    "provider_trans_id" varchar,
    "status" payment_status NOT NULL DEFAULT 'PENDING',
    "created_at" timestamptz NOT NULL DEFAULT now(),
    "updated_at" timestamptz NOT NULL DEFAULT now(),
    "deleted_at" timestamptz,
    "remark" varchar,
    FOREIGN KEY ("bank_identifier") REFERENCES "payment_methods" ("id"),
    FOREIGN KEY ("merchant_id") REFERENCES "merchants" ("id")
);