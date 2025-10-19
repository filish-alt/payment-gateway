CREATE TABLE public.plan_discounts (
	id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
	discount_id UUID NOT NULL,
	price_id UUID NOT NULL,
	amount DECIMAL(10,2) NOT NULL,
	created_at TIMESTAMPTZ NOT NULL DEFAULT now()::TIMESTAMPTZ,
	updated_at TIMESTAMPTZ NOT NULL DEFAULT now()::TIMESTAMPTZ,
	deleted_at TIMESTAMPTZ NULL,
	CONSTRAINT plan_discounts_price_id_fkey FOREIGN KEY (price_id) REFERENCES public.prices(id) ON DELETE CASCADE,
	CONSTRAINT plan_discounts_discount_id_fkey FOREIGN KEY (discount_id) REFERENCES public.discounts(id) ON DELETE CASCADE
);

CREATE UNIQUE INDEX unique_plan_discount ON public.plan_discounts (discount_id ASC, price_id);
