ALTER TABLE user_subscriptions
DROP CONSTRAINT user_subscriptions_price_id_fkey,
ADD CONSTRAINT user_subscriptions_price_id_fkey
FOREIGN KEY (price_id) REFERENCES
REFERENCES prices (id),
DROP CONSTRAINT user_subscription_discount,
ADD CONSTRAINT user_subscription_discount
FOREIGN KEY (discount_id) REFERENCES
REFERENCES discounts (id),
DROP CONSTRAINT user_subscriptions_customer_id_fkey,
ADD CONSTRAINT user_subscriptions_customer_id_fkey
FOREIGN KEY (customer_id)
REFERENCES customers (id);