CREATE TABLE public.callback_history (
	id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
	callback_id UUID NOT NULL,
	status public.call_back_statuses NOT NULL,
	response_code BIGINT NOT NULL,
	reason_failed VARCHAR NULL,
	retry_count BIGINT NOT NULL,
	next_retry_at TIMESTAMPTZ NULL,
	created_at TIMESTAMPTZ NOT NULL DEFAULT now()::TIMESTAMPTZ,
	updated_at TIMESTAMPTZ NOT NULL DEFAULT now()::TIMESTAMPTZ,
	deleted_at TIMESTAMPTZ NULL,
	CONSTRAINT callback_history_callback_id_fkey FOREIGN KEY (callback_id) REFERENCES public.call_backs(id) ON DELETE CASCADE
);

CREATE INDEX idx_callback_history_callback_id ON public.callback_history (callback_id);
