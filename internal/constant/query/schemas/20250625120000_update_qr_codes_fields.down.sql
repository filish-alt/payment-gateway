-- Drop the qr_code_payment_channels table
DROP TABLE IF EXISTS qr_code_payment_channels;

-- Remove the new fields from qr_codes table
ALTER TABLE qr_codes 
DROP COLUMN IF EXISTS name,
DROP COLUMN IF EXISTS description;

