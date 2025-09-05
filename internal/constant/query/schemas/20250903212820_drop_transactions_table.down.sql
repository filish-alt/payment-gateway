CREATE TABLE transactions (
	id UUID NOT NULL DEFAULT gen_random_uuid(),
	provider_trans_id STRING NULL,
	payment_id UUID NOT NULL,
	customer_id UUID NOT NULL,
	payment_method UUID NOT NULL,
	trans_time STRING NOT NULL,
	status payment_status NOT NULL DEFAULT 'PENDING',
	created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
	updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
	deleted_at TIMESTAMPTZ NULL,
	amount DECIMAL NOT NULL,
	acc_transaction_id UUID NULL,
	CONSTRAINT transactions_pkey PRIMARY KEY (id),
	CONSTRAINT transactions_payment_method_fkey FOREIGN KEY (payment_method) REFERENCES payment_methods(id) ON DELETE CASCADE,
	CONSTRAINT transactions_customer_id_fkey FOREIGN KEY (customer_id) REFERENCES customers(id) ON DELETE CASCADE,
	CONSTRAINT transactions_payment_id_fkey FOREIGN KEY (payment_id) REFERENCES payment_intents(id) ON DELETE CASCADE,
	UNIQUE INDEX unique_transaction (provider_trans_id, payment_method)
);