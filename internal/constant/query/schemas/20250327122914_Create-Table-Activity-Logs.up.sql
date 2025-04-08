CREATE TABLE IF NOT EXISTS activity_logs (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    merchant_id     UUID REFERENCES merchants(id) ON DELETE SET NULL,
    domain          TEXT NOT NULL,
    user_id         TEXT REFERENCES users(sso_id) ON DELETE SET NULL,
    action          TEXT NOT NULL CHECK (action IN ('GET', 'POST', 'PUT', 'PATCH', 'DELETE', 'HEAD', 'OPTIONS')),
    request_object  JSON NULL,
    response_object JSON NULL,
    url             TEXT NOT NULL,
    ip_address      TEXT NOT NULL, 
    status          TEXT NOT NULL CHECK (status IN ('success', 'failed')),
    error TEXT NULL,
    -- Device information
    user_agent      TEXT NULL,
    browser         TEXT NULL,
    os              TEXT NULL,
    os_version      TEXT NULL,
    device_type     TEXT NULL,
    device_model    TEXT NULL,
    app_version     TEXT NULL,
    
    -- Timestamps
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);
