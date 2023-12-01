CREATE SEQUENCE configs_version_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

CREATE TABLE configs
(
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    max_payout    DECIMAL NOT NULL DEFAULT 10000,
    min_payout    DECIMAL NOT NULL DEFAULT 100,
    tax           DECIMAL NOT NULL DEFAULT 500,
    vat           DECIMAL NOT NULL DEFAULT 200,
    service_fee   DECIMAL NOT NULL DEFAULT 500,
    version       INTEGER NOT NULL DEFAULT nextval('configs_version_seq'),
    status        status NOT NULL DEFAULT 'ACTIVE',
    created_at    TIMESTAMP NOT NULL DEFAULT now(),
    updated_at    TIMESTAMP NOT NULL DEFAULT now(),
    deleted_at    TIMESTAMP,
    constraint version unique (version)
);

