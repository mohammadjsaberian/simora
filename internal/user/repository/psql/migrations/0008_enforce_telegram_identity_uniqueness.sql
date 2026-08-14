-- +migrate Up

-- Telegram identities are externally global. The existing composite
-- constraint preserves tenant-level integrity; this partial index prevents
-- two tenants from claiming the same non-null Telegram account during races.
CREATE UNIQUE INDEX uq_users_telegram_user_id
    ON users(telegram_user_id)
    WHERE telegram_user_id IS NOT NULL;

-- +migrate Down

DROP INDEX IF EXISTS uq_users_telegram_user_id;
