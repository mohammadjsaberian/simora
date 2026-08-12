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

                       first_name VARCHAR(191),
                       last_name VARCHAR(191),


                       email VARCHAR(191) NOT NULL UNIQUE,
    
                       phone_number VARCHAR(20),

                       password_hash VARCHAR(255) NOT NULL,

                       is_staff BOOLEAN NOT NULL DEFAULT FALSE,

                       is_verified BOOLEAN NOT NULL DEFAULT FALSE,

                       status VARCHAR(20) NOT NULL DEFAULT 'active',

                       created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,

                       CONSTRAINT fk_users_tenant
                           FOREIGN KEY (tenant_id)
                               REFERENCES tenants(id),

                       CONSTRAINT fk_users_role
                           FOREIGN KEY (role_id)
                               REFERENCES roles(id)
                               ON DELETE RESTRICT

);
-- +migrate Down

DROP TABLE IF EXISTS users;

DROP TYPE IF EXISTS user_status;