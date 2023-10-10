CREATE TABLE merchant_discount (
    id UUID DEFAULT gen_random_uuid() PRIMARY KEY,
    discount_code VARCHAR(255) NOT NULL,
    merchant_id UUID NOT NULL,
    status STRING NOT NULL DEFAULT 'ACTIVE',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ,
    FOREIGN KEY (merchant_id) REFERENCES merchants (id),
    CONSTRAINT uniqu_merchant_discount UNIQUE (discount_code, merchant_id)
);