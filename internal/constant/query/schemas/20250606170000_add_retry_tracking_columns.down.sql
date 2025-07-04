-- Revert the changes by dropping the new columns
ALTER TABLE user_subscription_payment_methods
DROP COLUMN failed_attempts,
DROP COLUMN last_failed_at,
DROP COLUMN next_retry_at;

