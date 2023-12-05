-- Remove the foreign key constraint
ALTER TABLE payment_intents
DROP CONSTRAINT payment_intents_discount;

-- Remove the "discount_id" column
ALTER TABLE payment_intents
DROP COLUMN "discount_id";