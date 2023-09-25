ALTER TABLE payment_intents
ADD COLUMN merchant_id UUID NOT NULL,
ADD CONSTRAINT payment_intents_merchant_id
FOREIGN KEY (merchant_id) REFERENCES merchants(id);


