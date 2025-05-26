ALTER TABLE call_backs ADD CONSTRAINT check_object_id 
CHECK (((payment_intent_id IS NOT NULL) AND (user_subscription_id IS NULL)) 
    OR ((payment_intent_id IS NULL) AND (user_subscription_id IS NOT NULL)));