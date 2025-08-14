-- Create the ENUM type
CREATE TYPE payment_channel AS ENUM ('QR', 'LINK', 'DIRECT');

-- Add column to payment_intents table
ALTER TABLE payment_intents
ADD COLUMN channel payment_channel DEFAULT 'DIRECT',
ADD COLUMN payment_link_id UUID REFERENCES payment_links(id) ON DELETE SET NULL;