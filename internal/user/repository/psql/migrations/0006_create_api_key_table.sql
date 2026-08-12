-- +migrate Up

CREATE TYPE api_key_status AS ENUM (
    'active',
    'revoked'
);

CREATE TABLE api_keys (

                          id BIGSERIAL PRIMARY KEY,

                          tenant_id BIGINT NOT NULL,

                          name VARCHAR(191) NOT NULL,

                          api_key VARCHAR(255) NOT NULL UNIQUE,

                          status api_key_status NOT NULL DEFAULT 'active',

                          expires_at TIMESTAMPTZ,

                          created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

                          CONSTRAINT fk_api_keys_tenant
                              FOREIGN KEY (tenant_id)
                                  REFERENCES tenants(id)
                                  ON DELETE CASCADE
);

CREATE INDEX idx_api_keys_tenant
    ON api_keys(tenant_id);

-- +migrate Down

DROP TABLE IF EXISTS api_keys;

DROP TYPE IF EXISTS api_key_status;