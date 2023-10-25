CREATE TABLE discount_codes (
    id UUID DEFAULT gen_random_uuid() PRIMARY KEY,
    code VARCHAR(255) NOT NULL,
    merchant_id UUID NOT NULL,
    status status NOT NULL DEFAULT 'PENDING',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ,
    FOREIGN KEY (merchant_id) REFERENCES merchants (id)
    -- CONSTRAINT uniqu_merchant_discount UNIQUE (discount_code, merchant_id) where (deleted_at is null)
);
-- Create a unique partial index
CREATE UNIQUE INDEX "uniqu_merchant_discount" ON "discount_codes" ("code", "merchant_id") where (deleted_at is null);