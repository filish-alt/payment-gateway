-- Corrected SQL script
CREATE TABLE per_subscription_plan_discounts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    discount_id UUID NOT NULL,
    price_id UUID NOT NULL,
    amount DECIMAL(10,2) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ NULL,
    CONSTRAINT per_subscription_plan_discounts_price_id_fkey FOREIGN KEY (price_id) REFERENCES prices(id) ON DELETE CASCADE,
    CONSTRAINT per_subscription_plan_discounts_discount_id_fkey FOREIGN KEY (discount_id) REFERENCES discounts(id) ON DELETE CASCADE
);
CREATE UNIQUE INDEX unique_plan_discount on per_subscription_plan_discounts (discount_id,price_id);
ALTER TABLE discounts DROP COLUMN IF EXISTS price_ids;