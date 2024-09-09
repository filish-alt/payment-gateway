-- rename discount_type to amount_type
ALTER TYPE discount_type RENAME TO amount_type;
-- change the column type from discount_type to amount_type
ALTER TABLE discounts
ALTER COLUMN discount_type
TYPE amount_type
USING discount_type::amount_type;