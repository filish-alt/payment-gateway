ALTER TABLE bill_shares
ADD CONSTRAINT fk_bill_shares_payment_intent_id 
FOREIGN KEY (payment_intent_id) REFERENCES payment_intents(id)ON DELETE CASCADE;
