-- Revert the column type change from amount_type back to discount_type
ALTER TABLE discounts
ALTER COLUMN discount_type
TYPE discount_type
USING discount_type::discount_type;

-- Rename amount_type back to discount_type
ALTER TYPE amount_type RENAME TO discount_type;