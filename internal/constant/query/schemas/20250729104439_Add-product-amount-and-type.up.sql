-- Create the ENUM type
CREATE TYPE product_type AS ENUM ('ONETIME', 'RECURRING');

-- Add amount and type column to products table
ALTER TABLE products
ADD COLUMN amount DECIMAL,
ADD COLUMN type  product_type ;