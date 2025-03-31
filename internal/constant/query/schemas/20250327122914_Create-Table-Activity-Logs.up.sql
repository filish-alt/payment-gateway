CREATE TABLE IF NOT EXISTS activity_logs
(
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    merchant_id     UUID NULL REFERENCES merchants (id) ON DELETE CASCADE,
    domain          TEXT NOT NULL,
    user_id         STRING NULL REFERENCES users (sso_id) ON DELETE CASCADE,
    action          TEXT NOT NULL,
    request_object  JSON NULL,
    response_object JSON NULL,
    url             TEXT NOT NULL,
    ip_address      TEXT NOT NULL,
    -- New device information columns:
    user_agent      TEXT NULL,
    browser         TEXT NULL,
    os              TEXT NULL,
    device_type     TEXT NULL,
    device_model    TEXT NULL,
    app_version     TEXT NULL,
    os_version      TEXT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at      TIMESTAMPTZ NULL
);