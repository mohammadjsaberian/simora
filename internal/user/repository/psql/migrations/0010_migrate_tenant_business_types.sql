-- +migrate Up

ALTER TYPE tenant_business_type RENAME TO tenant_business_type_legacy;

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
            WHEN 'restaurant' THEN 'food_and_beverage'
            WHEN 'service' THEN 'other'
            WHEN 'saas' THEN 'other'
            ELSE business_type::text
        END
    )::tenant_business_type;

DROP TYPE tenant_business_type_legacy;

-- +migrate Down

ALTER TYPE tenant_business_type RENAME TO tenant_business_type_current;

CREATE TYPE tenant_business_type AS ENUM (
    'ecommerce',
    'retail',
    'restaurant',
    'service',
    'finance',
    'insurance',
    'education',
    'healthcare',
    'gaming',
    'media',
    'saas',
    'other'
);

ALTER TABLE tenants
    ALTER COLUMN business_type TYPE tenant_business_type
    USING (
        CASE business_type::text
            WHEN 'food_and_beverage' THEN 'restaurant'
            WHEN 'clothing' THEN 'other'
            ELSE business_type::text
        END
    )::tenant_business_type;

DROP TYPE tenant_business_type_current;
