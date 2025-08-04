-- Create payment link table 
CREATE TABLE payment_links (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  merchant_id UUID NOT NULL,
  title STRING NOT NULL,
  status status NOT NULL,
  expires_at TIMESTAMP,
  created_at TIMESTAMP DEFAULT now()
);

ALTER TABLE payment_links ADD COLUMN total_amount DECIMAL;
ALTER TABLE payment_links ADD COLUMN max_usage INT8 NULL; 
ALTER TABLE payment_links ADD COLUMN code VARCHAR UNIQUE NOT NULL; 
