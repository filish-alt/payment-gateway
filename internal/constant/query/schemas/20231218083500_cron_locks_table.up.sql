CREATE TABLE cron_locks (
name STRING NOT NULL,
locked BOOL NOT NULL DEFAULT false,
updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
CONSTRAINT cron_locks_pkey PRIMARY KEY (name)
);