ALTER TABLE payment_methods
    DROP COLUMN "require_payment_initiation";
ALTER TABLE user_subscriptions
    ADD COLUMN "require_payment_initiation"  status_bool;