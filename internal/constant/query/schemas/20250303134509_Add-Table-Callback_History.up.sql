CREATE TABLE callback_history (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    callback_id UUID NOT NULL,
    status call_back_statuses NOT NULL,
    response_code INT8 NOT NULL,
    reason_failed VARCHAR NULL,
    retry_count INT8 NOT NULL,
    next_retry_at TIMESTAMPTZ NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ NULL
);
CREATE INDEX idx_callback_history_callback_id ON callback_history(callback_id);

ALTER TABLE callback_history
ADD CONSTRAINT callback_history_callback_id_fkey
FOREIGN KEY (callback_id) REFERENCES call_backs(id) ON DELETE CASCADE;