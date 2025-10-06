ALTER TABLE user_subscriptions
    ALTER COLUMN trial_start TYPE TIMESTAMPTZ,
    ALTER COLUMN trial_end TYPE TIMESTAMPTZ,
    ALTER COLUMN current_period_start TYPE TIMESTAMPTZ,
    ALTER COLUMN current_period_end TYPE TIMESTAMPTZ,
    ALTER COLUMN cancelled_at TYPE TIMESTAMPTZ;
