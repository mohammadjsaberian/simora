-- +migrate Up

CREATE TABLE businesses (
                            id BIGSERIAL PRIMARY KEY,

                            tenant_id BIGINT NOT NULL UNIQUE,

                            name VARCHAR(255) NOT NULL,

                            business_type VARCHAR(50) NOT NULL,

                            business_subtype VARCHAR(100),

                            description TEXT,

                            currency VARCHAR(3) NOT NULL,

                            timezone VARCHAR(100) NOT NULL,

                            created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

                            updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_businesses_business_type
    ON businesses (business_type);


-- +migrate Down

DROP INDEX IF EXISTS idx_businesses_business_type;

DROP TABLE IF EXISTS businesses;