ALTER TABLE call_backs
DROP CONSTRAINT call_backs_payment_intent_id_fkey,
ADD CONSTRAINT call_backs_payment_intent_id_fkey
FOREIGN KEY (payment_intent_id)
REFERENCES payment_intents (id)
ON DELETE CASCADE;