-- +migrate Up

ALTER TABLE categories
    ADD CONSTRAINT uq_categories_id_business UNIQUE (id, business_id);

ALTER TABLE products
    DROP CONSTRAINT fk_products_category,
    ADD CONSTRAINT fk_products_business_category
        FOREIGN KEY (category_id, business_id)
        REFERENCES categories(id, business_id)
        ON DELETE RESTRICT;

-- +migrate Down

ALTER TABLE products
    DROP CONSTRAINT IF EXISTS fk_products_business_category,
    ADD CONSTRAINT fk_products_category
        FOREIGN KEY (category_id)
        REFERENCES categories(id)
        ON DELETE RESTRICT;

ALTER TABLE categories
    DROP CONSTRAINT IF EXISTS uq_categories_id_business;
