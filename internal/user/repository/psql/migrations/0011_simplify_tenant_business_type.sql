-- +migrate Up

ALTER TYPE tenant_business_type RENAME TO tenant_business_type_legacy;

CREATE TYPE tenant_business_type AS ENUM (
    'retail',
    'food_and_beverage',
    'education',
    'healthcare',
    'other'
);

ALTER TABLE tenants
ALTER COLUMN business_type TYPE tenant_business_type
    USING (
        CASE business_type::text
            WHEN 'ecommerce' THEN 'retail'
            WHEN 'clothing' THEN 'retail'
            WHEN 'finance' THEN 'other'
            WHEN 'insurance' THEN 'other'
            WHEN 'gaming' THEN 'other'
            WHEN 'media' THEN 'other'
            ELSE business_type::text
        END
    )::tenant_business_type;

DROP TYPE tenant_business_type_legacy;


-- +migrate Down

ALTER TYPE tenant_business_type RENAME TO tenant_business_type_current;

CREATE TYPE tenant_business_type AS ENUM (
    'ecommerce',
    'retail',
    'food_and_beverage',
    'clothing',
    'finance',
    'insurance',
    'education',
    'healthcare',
    'gaming',
    'media',
    'other'
);

ALTER TABLE tenants
ALTER COLUMN business_type TYPE tenant_business_type
    USING (
        CASE business_type::text
            WHEN 'retail' THEN 'retail'
            WHEN 'food_and_beverage' THEN 'food_and_beverage'
            WHEN 'education' THEN 'education'
            WHEN 'healthcare' THEN 'healthcare'
            WHEN 'other' THEN 'other'
        END
    )::tenant_business_type;

DROP TYPE tenant_business_type_current;