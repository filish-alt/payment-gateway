-- Add amount and type column to products table
ALTER TABLE products
ADD COLUMN amount DECIMAL,
ADD COLUMN type   STRING ;