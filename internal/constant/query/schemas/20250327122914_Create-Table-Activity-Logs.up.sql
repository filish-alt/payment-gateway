CREATE TABLE IF NOT EXISTS activity_logs
(
    id              UUID PRIMARY KEY     DEFAULT gen_random_uuid(),
    merchant_id     UUID        NULL REFERENCES merchants (id) ON DELETE CASCADE,
    domain          TEXT        NOT NULL,
    user_id         UUID        NULL REFERENCES users (sso_id) ON DELETE CASCADE,
    action          TEXT        NOT NULL,
    request_object  JSON        NULL,
    response_object JSON        NULL,
    url             TEXT        NOT NULL,
    ip_address      TEXT        NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ NULL
);

-- Add constraint for merchant_id requirement
ALTER TABLE activity_logs 
ADD CONSTRAINT chk_merchant_id_required 
CHECK (
    (domain IN ('merchant', 'user') AND merchant_id IS NOT NULL)
    OR (domain IN ('checkout', 'system'))
);

-- Add constraint for user_id requirement
ALTER TABLE activity_logs 
ADD CONSTRAINT chk_user_id_required 
CHECK (
    (domain != 'checkout' AND user_id IS NOT NULL)
    OR (domain = 'checkout')
);
