-- +migrate Up

ALTER TABLE tenants
    ADD CONSTRAINT uq_tenants_name UNIQUE (name);

-- +migrate Down

ALTER TABLE tenants
    DROP CONSTRAINT IF EXISTS uq_tenants_name;
