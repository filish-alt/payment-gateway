-- Remove amount and type column from products table
ALTER TABLE products
DROP COLUMN amount;
DROP COLUMN type;