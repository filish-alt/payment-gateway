ALTER TABLE payment_intents
ALTER COLUMN callback_url SET NOT NULL,
ALTER COLUMN return_url SET NOT NULL,
ALTER COLUMN third_party_payment_id SET NOT NULL;