-- Add the "discount_id" column
ALTER TABLE user_subscription_payment_methods
ADD COLUMN "total_cycles_paid" INT8;