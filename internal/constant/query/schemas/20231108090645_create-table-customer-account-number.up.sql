CREATE TABLE customer_account_numbers (
    id UUID PRIMARY KEY DEFAULT (gen_random_uuid()),
    customer_id UUID NOT NULL,
    payment_method_id UUID NOT NULL,
    account_number VARCHAR(255) NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT now(),
    updated_at TIMESTAMP NOT NULL DEFAULT now(),
    deleted_at TIMESTAMP,
    FOREIGN KEY (customer_id) REFERENCES customers (id),
    FOREIGN KEY (payment_method_id) REFERENCES payment_methods (id),
    CONSTRAINT customer_account_numbers_customer_id_payment_method_id_account_number_key UNIQUE (customer_id, payment_method_id, account_number)
);