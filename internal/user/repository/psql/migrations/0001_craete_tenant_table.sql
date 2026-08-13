-- +migrate Up

CREATE TYPE tenant_business_type AS ENUM (
    'ecommerce',
    'retail',
    'restaurant',
    'service',
    'finance',
    'insurance',
    'education',
    'healthcare',
    'gaming',
    'media',
    'saas',
    'other'
);

CREATE TYPE tenant_status AS ENUM (
    'active',
    'inactive'
);

CREATE TABLE tenants (
                         id BIGSERIAL PRIMARY KEY,

                         name VARCHAR(191) NOT NULL,

                         business_type tenant_business_type NOT NULL,

                         status tenant_status NOT NULL DEFAULT 'active',

                         created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_tenants_status
    ON tenants(status);

-- +migrate Down

DROP TABLE IF EXISTS tenants;

DROP TYPE IF EXISTS tenant_status;

DROP TYPE IF EXISTS tenant_business_type;