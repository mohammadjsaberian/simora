-- +migrate Up

ALTER TABLE businesses
    ADD COLUMN country VARCHAR(2),
    ADD COLUMN setup_completed BOOLEAN NOT NULL DEFAULT FALSE;

-- +migrate Down

ALTER TABLE businesses
    DROP COLUMN IF EXISTS setup_completed,
    DROP COLUMN IF EXISTS country;
