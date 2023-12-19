CREATE TABLE call_backs (
id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
trials INT8 NOT NULL,
status call_back_statuses NOT NULL DEFAULT 'PROCESSING',
url STRING NULL,
call_back_action STRING NULL,
payment_intent_id UUID NULL,
created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
deleted_at TIMESTAMPTZ NULL,
source STRING NULL,
locked BOOL NOT NULL,
user_subscription_id UUID NULL,
CONSTRAINT check_object_id CHECK (((payment_intent_id IS NOT NULL) AND (user_subscription_id IS NULL)) OR ((payment_intent_id IS NULL) AND (user_subscription_id IS NOT NULL)))
);

ALTER TABLE call_backs 
ADD CONSTRAINT call_backs_payment_intent_id_fkey 
FOREIGN KEY (payment_intent_id) REFERENCES payment_intents(id) ON DELETE CASCADE;