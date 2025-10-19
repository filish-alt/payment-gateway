CREATE TABLE products (
	id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
	name TEXT NOT NULL,
	branch_id UUID NULL,
	merchant_id UUID NOT NULL,
	description TEXT NULL,
	status status NOT NULL DEFAULT 'ACTIVE'::status,
	upgrade_policy upgrade_policy NOT NULL DEFAULT 'OVERWRITE'::upgrade_policy,
	created_at TIMESTAMPTZ NOT NULL DEFAULT now()::TIMESTAMPTZ,
	updated_at TIMESTAMPTZ NOT NULL DEFAULT now()::TIMESTAMPTZ,
	deleted_at TIMESTAMPTZ NULL,
	picture_url VARCHAR(255) NULL,
	amount DECIMAL NULL,
	type product_type NULL,
	CONSTRAINT products_merchant_id_fkey FOREIGN KEY (merchant_id) REFERENCES merchants(id) ON DELETE CASCADE NOT VALID,
	CONSTRAINT products_branch_id_fkey FOREIGN KEY (branch_id) REFERENCES branches(id) ON DELETE CASCADE NOT VALID
);