-- +migrate Up

CREATE TABLE permissions (
                             id BIGSERIAL PRIMARY KEY,

                             name VARCHAR(150) NOT NULL UNIQUE,

                             description TEXT
);

-- +migrate Down

DROP TABLE IF EXISTS permissions;