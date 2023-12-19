CREATE TABLE payment_intents (
id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
third_party_payment_id STRING NOT NULL,
payment_type STRING NOT NULL,
amount DECIMAL NOT NULL,
reason_failed STRING NULL,
currency_id UUID NOT NULL,
callback_url STRING NOT NULL,
return_url STRING NOT NULL,
branch_id UUID NULL,
description STRING NULL,
extra JSON NULL,
status payment_status NOT NULL DEFAULT 'PENDING',
split_bill status_bool NOT NULL DEFAULT 'NO',
bill_ref_no STRING NULL,
created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
deleted_at TIMESTAMPTZ NULL,
expire_at TIMESTAMPTZ NULL,
user_subscription_method_id UUID NULL,
customer_id UUID NOT NULL,
merchant_id UUID NOT NULL,
discount_id UUID NULL
);


ALTER TABLE payment_intents 
ADD CONSTRAINT payment_intents_branch_id_fkey 
FOREIGN KEY (branch_id) REFERENCES branches(id) ON DELETE CASCADE;
ALTER TABLE payment_intents 
ADD CONSTRAINT payment_intents_user_subscription_method 
FOREIGN KEY (user_subscription_method_id) REFERENCES user_subscription_payment_methods(id) ON DELETE CASCADE;
ALTER TABLE payment_intents 
ADD CONSTRAINT fk_payment_intent_customer_id 
FOREIGN KEY (customer_id) REFERENCES customers(id) ON DELETE CASCADE;
ALTER TABLE payment_intents 
ADD CONSTRAINT payment_intents_merchant_id 
FOREIGN KEY (merchant_id) REFERENCES merchants(id) ON DELETE CASCADE;
ALTER TABLE payment_intents 
ADD CONSTRAINT payment_intents_currency_id_fkey 
FOREIGN KEY (currency_id) REFERENCES currencies(id) ON DELETE CASCADE;
ALTER TABLE payment_intents 
ADD CONSTRAINT payment_intents_discount 
FOREIGN KEY (discount_id) REFERENCES discounts(id);