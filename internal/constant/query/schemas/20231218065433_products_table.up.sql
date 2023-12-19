CREATE TABLE products (
id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
name STRING NOT NULL,
branch_id UUID NULL,
merchant_id UUID NOT NULL,
description STRING NULL,
status status NOT NULL DEFAULT 'ACTIVE',
upgrade_policy upgrade_policy NOT NULL DEFAULT 'OVERWRITE',
created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
deleted_at TIMESTAMPTZ NULL
);

ALTER TABLE products 
ADD CONSTRAINT products_merchant_id_fkey 
FOREIGN KEY (merchant_id) REFERENCES merchants(id) ON DELETE CASCADE;
ALTER TABLE products 
ADD CONSTRAINT products_branch_id_fkey 
FOREIGN KEY (branch_id) REFERENCES branches(id) ON DELETE CASCADE;