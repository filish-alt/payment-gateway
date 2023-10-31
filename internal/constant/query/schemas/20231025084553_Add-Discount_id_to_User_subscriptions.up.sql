-- Add the "discount_id" column
ALTER TABLE user_subscriptions
ADD COLUMN "discount_id" UUID;

-- Add a foreign key constraint
ALTER TABLE user_subscriptions
ADD CONSTRAINT user_subscription_discount
FOREIGN KEY ("discount_id") REFERENCES discounts("id");
