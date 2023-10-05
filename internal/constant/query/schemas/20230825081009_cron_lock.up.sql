CREATE TABLE cron_locks
(
    name       string primary key,
    locked     bool        not null default false,
    updated_at timestamptz not null default now()
);