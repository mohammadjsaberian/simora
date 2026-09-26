-- +migrate Up

DROP INDEX IF EXISTS idx_categories_business_name;
CREATE UNIQUE INDEX idx_categories_business_active_name
    ON categories (business_id, LOWER(name))
    WHERE archived_at IS NULL;

-- +migrate Down

DROP INDEX IF EXISTS idx_categories_business_active_name;
CREATE UNIQUE INDEX idx_categories_business_name
    ON categories (business_id, LOWER(name));
