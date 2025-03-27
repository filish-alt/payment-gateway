CREATE TABLE if not EXISTS activity_logs
(
    id              uuid PRIMARY KEY     DEFAULT gen_random_uuid(),
    user_id         uuid        NULL REFERENCES users (id) ON DELETE SET NULL,
    action          string      NOT NULL,
    request_object  json        NULL,
    response_object json        NULL,
    url             string      NOT NULL,
    ip_address      string      NOT NULL,
    created_at      timestamptz NOT NULL DEFAULT now()
);