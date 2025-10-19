CREATE TABLE public.payment_link_products (
	id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
	payment_link_id UUID NOT NULL,
	product_id UUID NOT NULL,
	merchant_quantity INT NOT NULL DEFAULT 1::INT8,
	allow_customer_quantity BOOLEAN NOT NULL DEFAULT false,
	min_quantity BIGINT NULL,
	max_quantity BIGINT NULL,
	created_at TIMESTAMP NULL DEFAULT now()::TIMESTAMP,
	updated_at TIMESTAMPTZ NOT NULL DEFAULT now()::TIMESTAMPTZ,
	deleted_at TIMESTAMPTZ NULL,
	CONSTRAINT payment_link_products_payment_link_id_fkey FOREIGN KEY (payment_link_id) REFERENCES public.payment_links(id) ON DELETE CASCADE,
	CONSTRAINT payment_link_products_product_id_fkey FOREIGN KEY (product_id) REFERENCES public.products(id) ON DELETE CASCADE
);

CREATE UNIQUE INDEX payment_link_products_payment_link_id_product_id_key ON public.payment_link_products (payment_link_id ASC, product_id);
