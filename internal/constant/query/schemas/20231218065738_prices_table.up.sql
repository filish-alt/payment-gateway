CREATE TABLE prices (
id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
name STRING NOT NULL,
product_id UUID NOT NULL,
currency_id UUID NOT NULL,
description STRING NULL,
amount DECIMAL NOT NULL,
expiration TIMESTAMPTZ NULL,
frequency frequency NOT NULL DEFAULT 'MONTH',
status status NOT NULL DEFAULT 'ACTIVE',
recurring_cycle INT8 NOT NULL,
frequency_interval INT8 NOT NULL,
created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
deleted_at TIMESTAMPTZ NULL,
immediate_cancel_require status_bool NOT NULL DEFAULT 'NO',
grace_period INTERVAL NOT NULL DEFAULT '02:00:00',
extra JSON NULL
);

ALTER TABLE public.prices 
ADD CONSTRAINT prices_currency_id_fkey 
FOREIGN KEY (currency_id) REFERENCES public.currencies(id) ON DELETE CASCADE;
ALTER TABLE public.prices 
ADD CONSTRAINT prices_product_id_fkey 
FOREIGN KEY (product_id) REFERENCES public.products(id) ON DELETE CASCADE;