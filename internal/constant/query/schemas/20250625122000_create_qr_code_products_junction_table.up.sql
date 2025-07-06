CREATE TABLE qr_code_products (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    qr_code_id UUID NOT NULL,
    product_id UUID NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ NULL,
    CONSTRAINT qr_code_products_qr_code_id_fkey FOREIGN KEY (qr_code_id) REFERENCES qr_codes (id) ON DELETE CASCADE,
    CONSTRAINT qr_code_products_product_id_fkey FOREIGN KEY (product_id) REFERENCES products (id) ON DELETE CASCADE
);

-- Add indexes for better performance
CREATE INDEX idx_qr_code_products_qr_code_id ON qr_code_products(qr_code_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_qr_code_products_product_id ON qr_code_products(product_id) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX qr_code_products_unique_active on  qr_code_products (qr_code_id, product_id) WHERE deleted_at IS NULL;

