-- +migrate Up

ALTER TABLE businesses
    ADD COLUMN business_model VARCHAR(40),
    ADD COLUMN offering_granularity VARCHAR(20) NOT NULL DEFAULT 'CATEGORY',
    ADD COLUMN business_stage VARCHAR(40),
    ADD COLUMN approximate_size VARCHAR(40);

ALTER TABLE categories
    ADD COLUMN archived_at TIMESTAMPTZ;

CREATE TABLE category_economics (
    id BIGSERIAL PRIMARY KEY,
    business_id BIGINT NOT NULL REFERENCES businesses(id) ON DELETE CASCADE,
    category_id BIGINT NOT NULL,
    period_month DATE NOT NULL,
    average_selling_price_minor BIGINT CHECK (average_selling_price_minor >= 0),
    average_direct_cost_minor BIGINT CHECK (average_direct_cost_minor >= 0),
    volume_milli BIGINT CHECK (volume_milli >= 0),
    volume_unit VARCHAR(40) NOT NULL DEFAULT '',
    revenue_minor BIGINT CHECK (revenue_minor >= 0),
    coverage VARCHAR(30) NOT NULL CHECK (coverage IN ('FULL_CATEGORY', 'DETAIL_ONLY')),
    source VARCHAR(30) NOT NULL,
    quality VARCHAR(20) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT fk_category_economics_business_category
        FOREIGN KEY (category_id, business_id)
        REFERENCES categories(id, business_id) ON DELETE RESTRICT,
    CONSTRAINT uq_category_economics_period UNIQUE (business_id, category_id, period_month)
);

CREATE INDEX idx_category_economics_business_period
    ON category_economics (business_id, period_month DESC);

-- Product ownership is already enforced in application code. This composite
-- key makes the same invariant available to business observations.
ALTER TABLE products
    ADD CONSTRAINT uq_products_id_business UNIQUE (id, business_id);

CREATE TABLE business_observations (
    id BIGSERIAL PRIMARY KEY,
    business_id BIGINT NOT NULL REFERENCES businesses(id) ON DELETE CASCADE,
    domain VARCHAR(30) NOT NULL,
    metric VARCHAR(60) NOT NULL,
    period_month DATE NOT NULL,
    category_id BIGINT,
    product_id BIGINT,
    dimension VARCHAR(80) NOT NULL DEFAULT '',
    amount_minor BIGINT CHECK (amount_minor >= 0),
    value_milli BIGINT CHECK (value_milli >= 0),
    unit VARCHAR(40) NOT NULL DEFAULT '',
    rate_basis_points INTEGER CHECK (rate_basis_points BETWEEN -1000000 AND 1000000),
    text_value TEXT,
    source VARCHAR(30) NOT NULL,
    quality VARCHAR(20) NOT NULL,
    observed_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT fk_observations_business_category
        FOREIGN KEY (category_id, business_id)
        REFERENCES categories(id, business_id) ON DELETE RESTRICT,
    CONSTRAINT fk_observations_business_product
        FOREIGN KEY (product_id, business_id)
        REFERENCES products(id, business_id) ON DELETE RESTRICT,
    CONSTRAINT ck_observation_has_value CHECK (
        quality IN ('UNKNOWN', 'SKIPPED') OR
        amount_minor IS NOT NULL OR value_milli IS NOT NULL OR
        rate_basis_points IS NOT NULL OR text_value IS NOT NULL
    )
);

CREATE UNIQUE INDEX uq_business_observation_metric_period
    ON business_observations (
        business_id, domain, metric, period_month,
        COALESCE(category_id, 0), COALESCE(product_id, 0), dimension
    );
CREATE INDEX idx_business_observations_period
    ON business_observations (business_id, period_month DESC, domain);

CREATE TABLE questionnaire_sessions (
    id BIGSERIAL PRIMARY KEY,
    business_id BIGINT NOT NULL REFERENCES businesses(id) ON DELETE CASCADE,
    mode VARCHAR(30) NOT NULL,
    period_key VARCHAR(10) NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'IN_PROGRESS',
    current_question_id VARCHAR(80) NOT NULL DEFAULT '',
    started_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    completed_at TIMESTAMPTZ,
    CONSTRAINT uq_questionnaire_session UNIQUE (business_id, mode, period_key)
);

CREATE TABLE questionnaire_answers (
    session_id BIGINT NOT NULL REFERENCES questionnaire_sessions(id) ON DELETE CASCADE,
    question_id VARCHAR(80) NOT NULL,
    value_json JSONB NOT NULL DEFAULT 'null'::jsonb,
    quality VARCHAR(20) NOT NULL,
    source VARCHAR(30) NOT NULL,
    observed_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (session_id, question_id)
);

-- +migrate Down

DROP TABLE IF EXISTS questionnaire_answers;
DROP TABLE IF EXISTS questionnaire_sessions;
DROP TABLE IF EXISTS business_observations;
DROP TABLE IF EXISTS category_economics;
ALTER TABLE products DROP CONSTRAINT IF EXISTS uq_products_id_business;
ALTER TABLE categories DROP COLUMN IF EXISTS archived_at;
ALTER TABLE businesses
    DROP COLUMN IF EXISTS approximate_size,
    DROP COLUMN IF EXISTS business_stage,
    DROP COLUMN IF EXISTS offering_granularity,
    DROP COLUMN IF EXISTS business_model;
