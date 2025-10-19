CREATE TABLE discounts (
	id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
	discount_codes_id UUID NOT NULL,
	payment_method_ids UUID[] NULL,
	max_budget BIGINT NULL,
	max_redemption BIGINT NULL,
	payment_type VARCHAR NOT NULL,
	max_redemption_per_user BIGINT NOT NULL,
	effective_to TIMESTAMPTZ NOT NULL,
	effective_from TIMESTAMPTZ NOT NULL,
	duration duration_enum NOT NULL,
	number_of_cycles BIGINT NULL,
	discount_type amount_type NOT NULL,
	amount DECIMAL(10,2) NOT NULL,
	currency_id UUID NOT NULL,
	status status NOT NULL DEFAULT 'PENDING'::status,
	created_at TIMESTAMPTZ NOT NULL DEFAULT now()::TIMESTAMPTZ,
	updated_at TIMESTAMPTZ NOT NULL DEFAULT now()::TIMESTAMPTZ,
	deleted_at TIMESTAMPTZ NULL,
	CONSTRAINT fk_merchant_discount_id FOREIGN KEY (discount_codes_id) REFERENCES discount_codes(id) ON DELETE CASCADE,
	CONSTRAINT fk_currency_id FOREIGN KEY (currency_id) REFERENCES currencies(id) ON DELETE CASCADE,
	CONSTRAINT check_max_budget_or_max_redemption CHECK (((max_budget IS NOT NULL) AND (max_redemption IS NULL)) OR ((max_redemption IS NOT NULL) AND (max_budget IS NULL))),
	CONSTRAINT check_number_of_cycles_based_on_duration CHECK (((duration = 'REPEATING'::duration_enum) AND (number_of_cycles IS NOT NULL)) OR ((duration != 'REPEATING'::duration_enum) AND (number_of_cycles IS NULL)))
);

CREATE UNIQUE INDEX unique_active_discount ON discounts (discount_codes_id) WHERE status = 'ACTIVE'::status;
