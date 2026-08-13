-- +migrate Up

CREATE TYPE user_status AS ENUM (
    'active',
    'inactive',
    'blocked'
);

CREATE TABLE users (
                       id BIGSERIAL PRIMARY KEY,

                       tenant_id BIGINT NOT NULL,
                       role_id BIGINT NOT NULL,

                       telegram_user_id BIGINT,

                       first_name VARCHAR(191),
                       last_name VARCHAR(191),

                       email VARCHAR(191) UNIQUE,
                       phone_number VARCHAR(20),
                       password_hash VARCHAR(255),


                       is_staff BOOLEAN NOT NULL DEFAULT FALSE,

                       is_verified BOOLEAN NOT NULL DEFAULT FALSE,

                       status user_status NOT NULL DEFAULT 'active',

                       created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

                       CONSTRAINT fk_users_tenant
                           FOREIGN KEY (tenant_id)
                               REFERENCES tenants(id)
                               ON DELETE RESTRICT,

                       CONSTRAINT fk_users_role
                           FOREIGN KEY (role_id)
                               REFERENCES roles(id)
                               ON DELETE RESTRICT,

                       CONSTRAINT uq_users_tenant_telegram
                           UNIQUE (tenant_id, telegram_user_id)
);

CREATE INDEX idx_users_tenant_id
    ON users(tenant_id);

CREATE INDEX idx_users_role_id
    ON users(role_id);

-- +migrate Down

DROP TABLE IF EXISTS users;

DROP TYPE IF EXISTS user_status;