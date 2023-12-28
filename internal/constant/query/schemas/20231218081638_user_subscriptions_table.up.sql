CREATE TABLE user_subscriptions (
id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
customer_id UUID NOT NULL,
price_id UUID NOT NULL,
status subscription_status NOT NULL DEFAULT 'PENDING',
last_paid TIMESTAMPTZ NULL,
next_payment_expected TIMESTAMPTZ NULL,
total_cycles_paid INT8 NULL,
remark STRING NULL,
processor_initiated status_bool NULL,
trial_start TIMESTAMP NULL,
trial_end TIMESTAMP NULL,
current_period_start TIMESTAMP NULL,
current_period_end TIMESTAMP NULL,
cancelled_at TIMESTAMP NULL,
third_party_id VARCHAR NOT NULL,
cancel_at_period_end status_bool NULL DEFAULT 'NO',
created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
deleted_at TIMESTAMPTZ NULL,
call_back_url VARCHAR NOT NULL,
return_url VARCHAR NOT NULL,
extra JSON NULL,
cancellation_detail JSON NULL,
discount_id UUID NULL
);
CREATE UNIQUE INDEX user_subscriptions_unique_customer_price on user_subscriptions(customer_id , price_id )
 WHERE (status = 'PENDING') OR ((status = 'ACTIVE') AND (cancel_at_period_end = 'NO'));

ALTER TABLE user_subscriptions 
ADD CONSTRAINT user_subscriptions_price_id_fkey 
FOREIGN KEY (price_id) REFERENCES prices(id) ON DELETE CASCADE;
ALTER TABLE user_subscriptions 
ADD CONSTRAINT user_subscription_discount 
FOREIGN KEY (discount_id) REFERENCES discounts(id) ON DELETE CASCADE;
ALTER TABLE user_subscriptions 
ADD CONSTRAINT user_subscriptions_customer_id_fkey 
FOREIGN KEY (customer_id) REFERENCES customers(id) ON DELETE CASCADE;