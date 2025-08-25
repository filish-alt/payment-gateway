-- Create payment link product relation table 
CREATE TABLE payment_link_products (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  payment_link_id UUID NOT NULL REFERENCES payment_links(id) ON DELETE CASCADE,
  product_id UUID NOT NULL REFERENCES products(id) ON DELETE CASCADE,
  merchant_quantity INT NOT NULL DEFAULT 1,
  allow_customer_quantity BOOLEAN NOT NULL DEFAULT false,
  min_quantity INT8,
  max_quantity INT8,
  created_at TIMESTAMP DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  deleted_at TIMESTAMPTZ NULL,
  UNIQUE(payment_link_id, product_id)
);
