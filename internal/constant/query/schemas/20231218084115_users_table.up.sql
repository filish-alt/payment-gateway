CREATE TABLE users (
id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
status status NOT NULL DEFAULT 'ACTIVE',
sso_id STRING NOT NULL,
created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
deleted_at TIMESTAMPTZ NULL
);
CREATE UNIQUE INDEX users_sso_id_key on users (sso_id);