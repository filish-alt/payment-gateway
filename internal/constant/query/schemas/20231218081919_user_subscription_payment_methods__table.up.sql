CREATE TABLE user_subscription_payment_methods (
id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
user_subscription_id UUID NOT NULL,
payment_method_id UUID NOT NULL,
status subscription_status NOT NULL DEFAULT 'PENDING',
created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
deleted_at TIMESTAMPTZ NULL,
reason_failed VARCHAR NULL
);

CREATE UNIQUE INDEX unique_active_subscription on user_subscription_payment_methods (user_subscription_id) WHERE status = 'ACTIVE';

ALTER TABLE user_subscription_payment_methods 
ADD CONSTRAINT user_subscription_payment_methods_user_subscription_id_fkey
FOREIGN KEY (user_subscription_id) REFERENCES user_subscriptions(id) ON DELETE CASCADE;

ALTER TABLE user_subscription_payment_methods 
ADD CONSTRAINT user_subscription_payment_methods_payment_method_id_fkey 
FOREIGN KEY (payment_method_id) REFERENCES payment_methods(id) ON DELETE CASCADE;