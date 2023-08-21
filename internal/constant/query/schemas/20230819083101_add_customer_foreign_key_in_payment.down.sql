
ALTER TABLE payment_intents
    Drop COLUMN "customer_id",
    Add column "customer_phone" STRING NOT NULL;