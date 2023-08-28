-- Create a unique partial index
CREATE UNIQUE INDEX "unique_active_subscription" ON "user_subscription_payment_methods" ("user_subscription_id") WHERE ("status" = 'ACTIVE');
