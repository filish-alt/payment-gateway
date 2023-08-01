-- Create 'seeds' table
CREATE TABLE IF NOT EXISTS "seeds" (
     name STRING NULL,
     rowid INT8 NOT VISIBLE NOT NULL DEFAULT unique_rowid(),
     CONSTRAINT "primary" PRIMARY KEY (rowid ASC),
     FAMILY "primary" (name, rowid)
 );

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

-- Create 'sub_accounts' table
CREATE TABLE IF NOT EXISTS "sub_accounts" (
  "id" UUID PRIMARY KEY DEFAULT (gen_random_uuid()),
  "business_id" UUID NOT NULL,
  "business_name" STRING,
  "account_name" STRING,
  "account_number" STRING,
  "split_value" numeric,
  "split_type" STRING,
  "status" status DEFAULT 'ACTIVE',
  "bank_id" UUID,
  "created_at" timestamptz,
  "updated_at" timestamptz,
  "deleted_at" timestamptz,
  FOREIGN KEY ("business_id") REFERENCES "businesses" ("id")
);

-- Create 'payout_config' table
CREATE TABLE IF NOT EXISTS "payout_config" (
  "id" UUID PRIMARY KEY DEFAULT (gen_random_uuid()),
  "business_id" UUID NOT NULL,
  "payout_duration" STRING,
  "child_products_payout_duration" STRING,
  "default_account" UUID NOT NULL,
  "status" status DEFAULT 'ACTIVE',
  "created_at" timestamptz DEFAULT (now()),
  "updated_at" timestamptz DEFAULT (now()),
  "deleted_at" timestamptz,
  FOREIGN KEY ("business_id") REFERENCES "businesses" ("id")
);

-- Create 'branches' table
CREATE TABLE IF NOT EXISTS "branches" (
  "id" UUID PRIMARY KEY DEFAULT (gen_random_uuid()),
  "business_id" UUID NOT NULL,
  "merchant_branch_code" STRING NOT NULL,
  "name" STRING,
  "phone" STRING,
  "address" STRING,
  "status" status DEFAULT 'ACTIVE',
  "email" STRING,
  "website" STRING,
  "is_default" status_bool,
  "created_at" timestamptz DEFAULT (now()),
  "updated_at" timestamptz DEFAULT (now()),
  "deleted_at" timestamptz,
  FOREIGN KEY ("business_id") REFERENCES "businesses" ("id")
);

-- Create 'business_bank_accounts' table
CREATE TABLE IF NOT EXISTS "business_bank_accounts" (
  "id" UUID PRIMARY KEY DEFAULT (gen_random_uuid()),
  "business_id" UUID NOT NULL,
  "account_number" STRING,
  "status" status DEFAULT 'ACTIVE',
  "bank_id" UUID,
  "created_at" timestamptz,
  "updated_at" timestamptz,
  "deleted_at" timestamptz,
  FOREIGN KEY ("business_id") REFERENCES "businesses" ("id")
);

-- Create 'payment_methods' table
CREATE TABLE IF NOT EXISTS "payment_methods" (
  "id" UUID PRIMARY KEY DEFAULT (gen_random_uuid()),
  "label" STRING,
  "name" STRING,
  "logo" STRING,
  "status" status DEFAULT 'ACTIVE',
  "web_support" status_bool DEFAULT 'YES',
  "bill_support" status_bool DEFAULT 'YES',
  "recurring_support" status_bool DEFAULT 'YES',
  "payout_support" status_bool DEFAULT 'YES',
  
  "updated_at" timestamptz DEFAULT (now()),
  "created_at" timestamptz DEFAULT (now()),
  "deleted_at" timestamptz
);

-- Create 'users' table
CREATE TABLE IF NOT EXISTS "users" (
  "id" UUID PRIMARY KEY DEFAULT (gen_random_uuid()),
  "sso_id" UUID UNIQUE NOT NULL DEFAULT (gen_random_uuid()),
  "created_at" timestamptz DEFAULT (now()),
  "updated_at" timestamptz DEFAULT (now()),
  "deleted_at" timestamptz
);

-- Create 'currency' table
CREATE TABLE IF NOT EXISTS "currencies" (
  "id" UUID PRIMARY KEY DEFAULT (gen_random_uuid()),
  "name" STRING,
  "code" STRING,
  "status" status DEFAULT 'ACTIVE',
  "created_at" timestamptz DEFAULT (now()),
  "updated_at" timestamptz DEFAULT (now()),
  "deleted_at" timestamptz
);

-- Create 'exchange_rate' table
CREATE TABLE IF NOT EXISTS "exchange_rate" (
  "id" UUID PRIMARY KEY DEFAULT (gen_random_uuid()),
  "currency_id" UUID,
  "rate_in_ETB" DECIMAL,
  "effective_from" timestamptz DEFAULT (now()),
  "effective_to" timestamptz,
  FOREIGN KEY ("currency_id") REFERENCES "currencies" ("id")
);



-- Create 'payment_intents' table
CREATE TABLE IF NOT EXISTS "payment_intents" (
  "id" UUID PRIMARY KEY DEFAULT (gen_random_uuid()),
  "third_party_payment_id" STRING,
  "user_subscription_id" UUID,
  "payment_type" STRING,
  "amount" DECIMAL,
  "status_code" STRING,
  "reason_failed" STRING,
  "currency_id" UUID,
  "call_back_url" STRING,
  "return_url" STRING,
  "branch_id" UUID,
  "description" STRING,
  "extra" JSON,
  "customer_phone" STRING,
  "status" payment_status DEFAULT 'PENDING',
  "split_bill" status_bool DEFAULT 'NO',
  "bill_ref_no" STRING,
  "created_at" timestamptz DEFAULT (now()),
  "updated_at" timestamptz DEFAULT (now()),
  "deleted_at" timestamptz,
  "expire_at" timestamptz,
  FOREIGN KEY ("branch_id") REFERENCES "branches" ("id"),
  FOREIGN KEY ("currency_id") REFERENCES "currencies" ("id")
);


-- Create 'customers' table
CREATE TABLE IF NOT EXISTS "customers" (
  "id" UUID PRIMARY KEY DEFAULT (gen_random_uuid()),
  "business_id" UUID NOT NULL,
  "full_name" STRING NOT NULL DEFAULT (''),
  "phone_number" STRING,
  "email" STRING,
  "status" status DEFAULT 'ACTIVE',
  "created_at" timestamptz DEFAULT (now()),
  "updated_at" timestamptz DEFAULT (now()),
  "deleted_at" timestamptz,
  FOREIGN KEY ("business_id") REFERENCES "businesses" ("id")
);

-- Create 'transactions' table
CREATE TABLE IF NOT EXISTS "transactions" (
  "id" UUID PRIMARY KEY DEFAULT (gen_random_uuid()),
  "provider_trans_id" STRING,
  "amount" STRING NOT NULL DEFAULT (''),
  "payment_id" UUID,
  "customer_id" UUID,
  "payment_method" UUID,
  "trans_time" STRING,
  "status" payment_status default 'PENDING',
  "created_at" timestamptz DEFAULT (now()),
  "updated_at" timestamptz DEFAULT (now()),
  "deleted_at" timestamptz,
  FOREIGN KEY ("payment_method") REFERENCES "payment_methods" ("id"),
  FOREIGN KEY ("customer_id") REFERENCES "customers" ("id"),
  FOREIGN KEY ("payment_id") REFERENCES "payment_intents" ("id")
);

-- Create 'call_backs' table
CREATE TABLE IF NOT EXISTS "call_backs" (
  "id" UUID PRIMARY KEY DEFAULT (gen_random_uuid()),
  "trials" INT8,
  "status" call_back_status default 'PROCESSING',
  "url" STRING,
  "call_back_action" STRING,
  "payment_intent_id" UUID,
  "created_at" timestamptz DEFAULT (now()),
  "updated_at" timestamptz DEFAULT (now()),
  "deleted_at" timestamptz,
  FOREIGN KEY ("payment_intent_id") REFERENCES "payment_intents" ("id")
);

-- Create 'call_back_status' table
CREATE TABLE IF NOT EXISTS "call_back_statuses" (
  "id" UUID PRIMARY KEY DEFAULT (gen_random_uuid()),
  "error" STRING,
  "status" status_bool default 'YES',
  "call_back_id" UUID NOT NULL,
  "created_at" timestamptz DEFAULT (now()),
  "updated_at" timestamptz DEFAULT (now()),
  "deleted_at" timestamptz,
   FOREIGN KEY ("call_back_id") REFERENCES "call_backs" ("id")
);

-- Create 'product_and_services' table
CREATE TABLE IF NOT EXISTS "products" (
  "id" UUID PRIMARY KEY DEFAULT (gen_random_uuid()),
  "name" STRING,
  "branch_id" UUID,
  "business_id" UUID,
  "description" STRING,
  "status" status_bool NOT null DEFAULT 'YES',
  "created_at" timestamptz DEFAULT (now()),
  "updated_at" timestamptz DEFAULT (now()),
  "deleted_at" timestamptz,
  FOREIGN KEY ("business_id") REFERENCES "businesses" ("id"),
  FOREIGN KEY ("branch_id") REFERENCES "branches" ("id")
);

-- Create 'prices' table
CREATE TABLE IF NOT EXISTS "prices" (
  "id" UUID PRIMARY KEY DEFAULT (gen_random_uuid()),
  "name" STRING NOT NULL,
  "product_id" UUID,
  "currency_id" UUID,
  "description" STRING,
  "amount" DECIMAL,
  "expiration" timestamptz,
  "frequency" frequency NOT NULL DEFAULT 'MONTH',
  "status" status DEFAULT 'ACTIVE',
  "recurring_cycle" INT8,
  "created_at" timestamptz DEFAULT (now()),
  "updated_at" timestamptz DEFAULT (now()),
  "deleted_at" timestamptz,
  FOREIGN KEY ("currency_id") REFERENCES "currencies" ("id"),
  FOREIGN KEY ("product_id") REFERENCES "products" ("id")
);

-- Create 'user_subscriptions' table
CREATE TABLE IF NOT EXISTS "user_subscriptions" (
  "id" UUID PRIMARY KEY DEFAULT (gen_random_uuid()),
  "customer_id" UUID NOT NULL,
  "price_id" UUID NOT NULL,
  "payment_method_id" UUID NOT NULL,
  "status" status DEFAULT 'ACTIVE',
  "last_paid" timestamptz,
  "next_payment_expected" timestamptz,
  "total_cycles_paid" INT8,
  "remark" STRING,
  "processor_initiated" status_bool,
  "trial_start" timestamp,
  "trial_end" timestamp,
  "current_period_start" timestamp,
  "current_period_end" timestamp,
  "cancelled_at" timestamp,
  "cancel_at_period_end" status_bool,
  "require_payment_initiation" status_bool,
  "created_at" timestamptz DEFAULT (now()),
  "updated_at" timestamptz DEFAULT (now()),
  "deleted_at" timestamptz,
  FOREIGN KEY ("price_id") REFERENCES "prices" ("id"),
  FOREIGN KEY ("customer_id") REFERENCES "customers" ("id"),
  FOREIGN KEY ("payment_method_id") REFERENCES "payment_methods" ("id")
);

-- Create 'topup_requests' table
CREATE TABLE IF NOT EXISTS "topup_requests" (
  "id" UUID PRIMARY KEY DEFAULT (gen_random_uuid()),
  "user_id" UUID,
  "provider_trans_id" STRING,
  "accounting_transaction_id" UUID,
  "amount" DECIMAL,
  "payment_method_id" UUID,
  "status" payment_status DEFAULT 'PENDING',
  "created_at" timestamptz DEFAULT (now()),
  "updated_at" timestamptz DEFAULT (now()),
  "deleted_at" timestamptz,
  
  FOREIGN KEY ("user_id") REFERENCES "users" ("id"),
  FOREIGN KEY ("payment_method_id") REFERENCES "payment_methods" ("id")
);

