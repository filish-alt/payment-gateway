CREATE TABLE public.qr_code_products (
	id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
	qr_code_id UUID NOT NULL,
	product_id UUID NOT NULL,
	created_at TIMESTAMPTZ NOT NULL DEFAULT now()::TIMESTAMPTZ,
	updated_at TIMESTAMPTZ NOT NULL DEFAULT now()::TIMESTAMPTZ,
	deleted_at TIMESTAMPTZ NULL,
	CONSTRAINT qr_code_products_qr_code_id_fkey FOREIGN KEY (qr_code_id) REFERENCES public.qr_codes(id) ON DELETE CASCADE,
	CONSTRAINT qr_code_products_product_id_fkey FOREIGN KEY (product_id) REFERENCES public.products(id) ON DELETE CASCADE
);

CREATE INDEX idx_qr_code_products_qr_code_id ON public.qr_code_products (qr_code_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_qr_code_products_product_id ON public.qr_code_products (product_id) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX qr_code_products_unique_active ON public.qr_code_products (qr_code_id ASC, product_id) WHERE deleted_at IS NULL;
