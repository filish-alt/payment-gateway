-- Add new columns for retry tracking
ALTER TABLE user_subscription_payment_methods
ADD COLUMN failed_attempts INT NULL DEFAULT 0,
ADD COLUMN last_failed_at TIMESTAMPTZ NULL,
ADD COLUMN next_retry_at TIMESTAMPTZ NULL;
-- 