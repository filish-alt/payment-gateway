ALTER TABLE payment_intents
DROP COLUMN User_Subscription_Method_id;
ALTER TABLE payment_intents
ADD COLUMN user_subscription_id UUID;
