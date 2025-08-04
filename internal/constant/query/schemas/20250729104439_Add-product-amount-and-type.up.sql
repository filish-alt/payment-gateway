-- Add amount and type column to products table
ALTER TABLE products
ADD COLUMN amount DECIMAL NOT NULL,
ADD COLUMN type   STRING NOT NULL;