CREATE TABLE branches (
id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
merchant_id UUID NOT NULL,
merchant_branch_code STRING NOT NULL,
name STRING NULL,
phone STRING NULL,
address STRING NULL,
status status NOT NULL DEFAULT 'ACTIVE',
email STRING NULL,
website STRING NULL,
is_default status_bool NOT NULL DEFAULT 'NO',
created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
deleted_at TIMESTAMPTZ NULL
);

ALTER TABLE branches 
ADD CONSTRAINT branches_merchant_id_fkey FOREIGN KEY (merchant_id) REFERENCES merchants(id)
ON DELETE CASCADE;