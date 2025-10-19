CREATE TABLE public.cron_locks (
	name TEXT NOT NULL,
	locked BOOLEAN NOT NULL DEFAULT false,
	updated_at TIMESTAMPTZ NOT NULL DEFAULT now()::TIMESTAMPTZ,
	CONSTRAINT cron_locks_pkey PRIMARY KEY (name)
);