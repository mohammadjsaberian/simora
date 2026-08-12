-- +migrate Up

CREATE TYPE tenant_type AS ENUM (
    'game',
    'app'
);

CREATE TYPE tenant_status AS ENUM (
    'active',
    'inactive'
);

CREATE TABLE tenants (

                         id BIGSERIAL PRIMARY KEY,

                         name VARCHAR(191) NOT NULL,

                         type tenant_type NOT NULL,

                         status tenant_status NOT NULL DEFAULT 'active',

                         created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_tenants_status
    ON tenants(status);

-- +migrate Down

DROP TABLE IF EXISTS tenants;

DROP TYPE IF EXISTS tenant_status;

DROP TYPE IF EXISTS tenant_type;