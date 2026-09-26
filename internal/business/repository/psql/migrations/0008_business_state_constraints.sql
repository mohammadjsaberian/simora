-- +migrate Up

ALTER TABLE businesses
    ADD CONSTRAINT ck_business_model
        CHECK (business_model IS NULL OR business_model IN (
            'PHYSICAL_PRODUCTS', 'SERVICES', 'SUBSCRIPTION', 'PROJECTS_CONTRACTS',
            'BOOKING_SESSION', 'MARKETPLACE', 'MIXED', 'OTHER'
        )),
    ADD CONSTRAINT ck_offering_granularity
        CHECK (offering_granularity IN ('CATEGORY', 'DETAILED', 'MIXED', 'IMPORT_READY'));

ALTER TABLE category_economics
    ADD CONSTRAINT ck_category_economics_source
        CHECK (source IN ('USER_REPORTED', 'IMPORTED', 'EXTERNAL', 'BUSINESS_OBSERVED', 'DERIVED')),
    ADD CONSTRAINT ck_category_economics_quality
        CHECK (quality IN ('EXACT', 'APPROXIMATE', 'UNKNOWN', 'SKIPPED')),
    ADD CONSTRAINT ck_category_economics_value
        CHECK (
            (quality IN ('UNKNOWN', 'SKIPPED') AND
             average_selling_price_minor IS NULL AND average_direct_cost_minor IS NULL AND
             volume_milli IS NULL AND revenue_minor IS NULL)
            OR
            (quality IN ('EXACT', 'APPROXIMATE') AND
             (average_selling_price_minor IS NOT NULL OR average_direct_cost_minor IS NOT NULL OR
              volume_milli IS NOT NULL OR revenue_minor IS NOT NULL))
        ),
    ADD CONSTRAINT ck_category_economics_volume_unit
        CHECK (volume_milli IS NULL OR LENGTH(TRIM(volume_unit)) > 0);

ALTER TABLE business_observations
    ADD CONSTRAINT ck_observation_domain
        CHECK (domain IN ('REVENUE', 'COST', 'DEMAND', 'CAPACITY', 'CUSTOMER', 'MARKETING', 'PRICING', 'ECONOMIC', 'EVENT')),
    ADD CONSTRAINT ck_observation_source
        CHECK (source IN ('USER_REPORTED', 'IMPORTED', 'EXTERNAL', 'BUSINESS_OBSERVED', 'DERIVED')),
    ADD CONSTRAINT ck_observation_quality
        CHECK (quality IN ('EXACT', 'APPROXIMATE', 'UNKNOWN', 'SKIPPED'));

ALTER TABLE questionnaire_sessions
    ADD CONSTRAINT ck_questionnaire_mode
        CHECK (mode IN ('ONBOARDING', 'MONTHLY_CHECKIN', 'DATA_COMPLETION')),
    ADD CONSTRAINT ck_questionnaire_status
        CHECK (status IN ('IN_PROGRESS', 'COMPLETE'));

ALTER TABLE questionnaire_answers
    ADD CONSTRAINT ck_questionnaire_answer_quality
        CHECK (quality IN ('EXACT', 'APPROXIMATE', 'UNKNOWN', 'SKIPPED')),
    ADD CONSTRAINT ck_questionnaire_answer_source
        CHECK (source IN ('USER_REPORTED', 'IMPORTED', 'EXTERNAL', 'BUSINESS_OBSERVED', 'DERIVED'));

-- +migrate Down

ALTER TABLE questionnaire_answers
    DROP CONSTRAINT IF EXISTS ck_questionnaire_answer_source,
    DROP CONSTRAINT IF EXISTS ck_questionnaire_answer_quality;
ALTER TABLE questionnaire_sessions
    DROP CONSTRAINT IF EXISTS ck_questionnaire_status,
    DROP CONSTRAINT IF EXISTS ck_questionnaire_mode;
ALTER TABLE business_observations
    DROP CONSTRAINT IF EXISTS ck_observation_quality,
    DROP CONSTRAINT IF EXISTS ck_observation_source,
    DROP CONSTRAINT IF EXISTS ck_observation_domain;
ALTER TABLE category_economics
    DROP CONSTRAINT IF EXISTS ck_category_economics_volume_unit,
    DROP CONSTRAINT IF EXISTS ck_category_economics_value,
    DROP CONSTRAINT IF EXISTS ck_category_economics_quality,
    DROP CONSTRAINT IF EXISTS ck_category_economics_source;
ALTER TABLE businesses
    DROP CONSTRAINT IF EXISTS ck_offering_granularity,
    DROP CONSTRAINT IF EXISTS ck_business_model;
