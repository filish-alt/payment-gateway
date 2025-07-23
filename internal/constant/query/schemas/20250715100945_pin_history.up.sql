-- Create PIN history table to track previous PINs
CREATE TABLE user_pin_history (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_sso_id STRING NOT NULL,
    pin_hash STRING NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ,
    CONSTRAINT user_pin_history_sso_id_fkey FOREIGN KEY (user_sso_id) REFERENCES users (sso_id) ON DELETE CASCADE
);

CREATE INDEX idx_user_pin_history_sso_id ON user_pin_history(user_sso_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_user_pin_history_created_at ON user_pin_history(created_at) WHERE deleted_at IS NULL;
