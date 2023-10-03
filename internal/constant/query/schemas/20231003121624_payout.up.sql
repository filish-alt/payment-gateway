Create table payouts(
  "id" UUID PRIMARY KEY DEFAULT (gen_random_uuid()),
  "paid_to" UUID NOT NULL,
  "amount" decimal NOT NULL,
  "status" payment_status NOT NULL DEFAULT 'PROCESSING',
  "transaction_id" UUID,
  "provider_trans_id" varchar,
  "remark" varchar,
  "reason_failed" varchar,
  "call_back_url" varchar NOT NULL,
  "created_at" timestamptz NOT NULL DEFAULT now(),
  "updated_at" timestamptz NOT NULL DEFAULT now(),
  "deleted_at" timestamptz,
  FOREIGN KEY ("paid_to") REFERENCES "merchant_bank_accounts" ("id")
)
