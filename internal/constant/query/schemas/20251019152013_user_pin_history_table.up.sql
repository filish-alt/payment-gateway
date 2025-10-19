CREATE TABLE public.user_pin_history (
	id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
	user_sso_id TEXT NOT NULL,
	pin_hash TEXT NOT NULL,
	created_at TIMESTAMPTZ NOT NULL DEFAULT now()::TIMESTAMPTZ,
	deleted_at TIMESTAMPTZ NULL,
	CONSTRAINT user_pin_history_sso_id_fkey FOREIGN KEY (user_sso_id) REFERENCES public.users(sso_id) ON DELETE CASCADE
);

CREATE INDEX idx_user_pin_history_sso_id ON public.user_pin_history (user_sso_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_user_pin_history_created_at ON public.user_pin_history (created_at) WHERE deleted_at IS NULL;
