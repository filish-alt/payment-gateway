ALTER TABLE payment_intents
DROP COLUMN user_subscription_id,
ADD COLUMN user_subscription_method_id UUID,
ADD CONSTRAINT payment_intents_user_subscription_method
FOREIGN KEY (user_subscription_method_id) REFERENCES user_subscription_payment_methods(id);


