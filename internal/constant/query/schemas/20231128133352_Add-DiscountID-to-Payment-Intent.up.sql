-- Add the "discount_id" column
ALTER TABLE payment_intents
ADD COLUMN "discount_id" UUID;

-- Add a foreign key constraint
ALTER TABLE payment_intents
ADD CONSTRAINT payment_intents_discount
FOREIGN KEY ("discount_id") REFERENCES discounts("id");