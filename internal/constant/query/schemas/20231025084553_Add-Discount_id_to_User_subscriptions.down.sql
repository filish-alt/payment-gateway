-- Remove the foreign key constraint
ALTER TABLE user_subscriptions
DROP CONSTRAINT user_subscription_discount;

-- Remove the "discount_id" column
ALTER TABLE user_subscriptions
DROP COLUMN "discount_id";
