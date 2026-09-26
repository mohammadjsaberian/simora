-- +migrate Up

CREATE TABLE categories (
    id BIGSERIAL PRIMARY KEY,
    business_id BIGINT NOT NULL REFERENCES businesses(id) ON DELETE CASCADE,
    name VARCHAR(100) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX idx_categories_business_name
    ON categories (business_id, LOWER(name));

CREATE INDEX idx_categories_business_id
    ON categories (business_id);

ALTER TABLE products
    ADD COLUMN category_id BIGINT;

INSERT INTO categories (business_id, name)
SELECT business_id, MIN(TRIM(category))
FROM products
WHERE category IS NOT NULL AND TRIM(category) <> ''
GROUP BY business_id, LOWER(TRIM(category));

UPDATE products AS product
SET category_id = category.id
FROM categories AS category
WHERE category.business_id = product.business_id
  AND LOWER(category.name) = LOWER(TRIM(product.category));

INSERT INTO categories (business_id, name)
SELECT DISTINCT product.business_id, 'Other'
FROM products AS product
WHERE product.category_id IS NULL
  AND NOT EXISTS (
      SELECT 1 FROM categories AS category
      WHERE category.business_id = product.business_id
        AND LOWER(category.name) = LOWER('Other')
  );

UPDATE products AS product
SET category_id = category.id
FROM categories AS category
WHERE product.category_id IS NULL
  AND category.business_id = product.business_id
  AND LOWER(category.name) = LOWER('Other');

ALTER TABLE products
    ALTER COLUMN category_id SET NOT NULL,
    ADD CONSTRAINT fk_products_category
        FOREIGN KEY (category_id) REFERENCES categories(id) ON DELETE RESTRICT;

CREATE INDEX idx_products_business_category
    ON products (business_id, category_id);

ALTER TABLE products
    DROP COLUMN category;

-- +migrate Down

ALTER TABLE products
    ADD COLUMN category VARCHAR(100);

UPDATE products AS product
SET category = category.name
FROM categories AS category
WHERE category.id = product.category_id;

DROP INDEX IF EXISTS idx_products_business_category;

ALTER TABLE products
    DROP CONSTRAINT IF EXISTS fk_products_category,
    DROP COLUMN IF EXISTS category_id;

DROP TABLE IF EXISTS categories;
