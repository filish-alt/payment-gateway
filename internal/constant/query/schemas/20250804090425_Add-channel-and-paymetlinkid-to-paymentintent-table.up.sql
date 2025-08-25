-- Create the ENUM type
CREATE TYPE payment_channel AS ENUM ('QR', 'LINK', 'WEB', 'PUSH');

-- Add column to payment_intents table
ALTER TABLE payment_intents
ADD COLUMN channel payment_channel DEFAULT 'WEB',
ADD COLUMN payment_link_id UUID REFERENCES payment_links(id) ON DELETE SET NULL;