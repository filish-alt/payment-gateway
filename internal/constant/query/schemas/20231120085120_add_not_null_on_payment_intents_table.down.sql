ALTER TABLE payment_intents
ALTER COLUMN callback_url DROP NOT NULL,
ALTER COLUMN return_url DROP NOT NULL,
ALTER COLUMN third_party_payment_id DROP NOT NULL;