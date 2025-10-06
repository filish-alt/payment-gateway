ALTER TABLE payment_intents
    ALTER COLUMN trial_start TYPE TIMESTAMP,
    ALTER COLUMN trial_end TYPE TIMESTAMP,
    ALTER COLUMN current_period_start TYPE TIMESTAMP,
    ALTER COLUMN current_period_end TYPE TIMESTAMP,
    ALTER COLUMN cancelled_at TYPE TIMESTAMP;
