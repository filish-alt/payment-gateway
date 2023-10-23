-- Create the table with the ENUM type and the CHECK constraint
CREATE TABLE discounts (
    id UUID DEFAULT gen_random_uuid() PRIMARY KEY,
    discount_codes_id UUID NOT NULL,
    price_ids UUID[],
    payment_method_ids UUID[],
    max_budget INT8,
    max_redemption INT8,
    max_redemption_per_user INT8 NOT NULL,
    effective_to TIMESTAMPTZ NOT NULL,
    effective_from TIMESTAMPTZ NOT NULL,
    duration duration_enum NOT NULL,
    number_of_cycles INT8,
    discount_type discount_type NOT NULL,
    -- percentage_off DECIMAL(5, 2),
    amount DECIMAL(10, 2),
    currency_id UUID,
    status status NOT NULL DEFAULT 'PENDING',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ,
    CONSTRAINT fk_merchant_discount_id FOREIGN KEY (discount_codes_id) REFERENCES discount_codes(id),
    CONSTRAINT fk_currency_id FOREIGN KEY (currency_id) REFERENCES currencies (id),
    CONSTRAINT check_max_budget_or_max_redemption 
        CHECK ((max_budget IS NOT NULL AND max_redemption IS NULL) OR 
               (max_redemption IS NOT NULL AND max_budget IS NULL)),
    CONSTRAINT check_number_of_cycles_based_on_duration 
        CHECK ((duration = 'REPEATING' AND number_of_cycles IS NOT NULL) OR 
               (duration <> 'REPEATING' AND number_of_cycles IS NULL))
);
-- Create a unique partial index
CREATE UNIQUE INDEX "unique_active_discount" ON "discounts" ("discount_codes_id") WHERE ("status" = 'ACTIVE');

