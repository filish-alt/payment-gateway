ALTER TABLE call_backs
ADD COLUMN locked BOOLEAN NOT NULL;
ALTER TABLE call_backs
ALTER COLUMN payment_intent_id DROP NOT NULL;
ALTER TABLE call_backs
ADD COLUMN user_subscription_id UUID NULL;
ALTER TABLE call_backs
ADD CONSTRAINT check_object_id CHECK (
        (
            payment_intent_id IS NOT NULL
            AND user_subscription_id IS NULL
        )
        OR (
            payment_intent_id IS NULL
            AND user_subscription_id IS NOT NULL
        )
    );