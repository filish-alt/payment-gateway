-- Create payment link table 
CREATE TABLE payment_links (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  merchant_id UUID NOT NULL,
  wallet_id UUID NULL,
  title STRING NOT NULL,
  link_url STRING NOT NULL,
  status status NOT NULL DEFAULT 'ACTIVE',
  expires_at TIMESTAMP,
  description STRING NULL,
  amount DECIMAL NULL,
  currency_id UUID NOT NULL,
  customer_phone STRING NULL,
  customer_name STRING NULL,
  customer_email STRING NULL,
  payment_method_list UUID[] NULL,
  is_product_based status_bool NOT NULL DEFAULT 'NO',
  created_at TIMESTAMP DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  deleted_at TIMESTAMPTZ NULL
);

ALTER TABLE payment_links ADD COLUMN total_amount DECIMAL;
ALTER TABLE payment_links ADD COLUMN max_usage INT8 NULL; 
ALTER TABLE payment_links ADD COLUMN code VARCHAR UNIQUE NOT NULL; 

ALTER TABLE payment_links 
ADD CONSTRAINT payment_links_merchant_id_fkey 
FOREIGN KEY (merchant_id) REFERENCES merchants(id) ON DELETE CASCADE;

ALTER TABLE payment_links 
ADD CONSTRAINT payment_links_currency_id_fkey 
FOREIGN KEY (currency_id) REFERENCES currencies(id) ON DELETE CASCADE;

ALTER TABLE payment_links 
ADD CONSTRAINT payment_links_wallet_id_fkey 
FOREIGN KEY (wallet_id) REFERENCES wallets(id) ON DELETE SET NULL;

CREATE INDEX idx_payment_links_wallet_id ON payment_links(wallet_id);
CREATE INDEX idx_payment_links_merchant_id ON payment_links(merchant_id);
CREATE INDEX idx_payment_links_short_code ON payment_links(code);
CREATE INDEX idx_payment_links_status ON payment_links(status);
CREATE INDEX idx_payment_links_expires_at ON payment_links(expires_at);
CREATE INDEX idx_payment_links_created_at ON payment_links(created_at);

