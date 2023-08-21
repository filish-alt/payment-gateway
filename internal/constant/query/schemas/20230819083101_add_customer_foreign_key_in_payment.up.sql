
ALTER TABLE payment_intents
    ADD COLUMN "customer_id" UUID NOT NULL,
    Drop column "customer_phone",
    ADD CONSTRAINT fk_payment_intent_customer_id FOREIGN KEY (customer_id) REFERENCES customers(id);