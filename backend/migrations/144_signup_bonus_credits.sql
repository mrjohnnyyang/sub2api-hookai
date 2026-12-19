-- Signup bonus credits with real expiration.
-- These credits are independent from users.balance, but count toward effective
-- wallet balance and are consumed before permanent balance.

CREATE TABLE IF NOT EXISTS user_bonus_credits (
    id               BIGSERIAL PRIMARY KEY,
    user_id          BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    source           VARCHAR(50) NOT NULL DEFAULT 'signup_bonus',
    initial_amount   DECIMAL(20,8) NOT NULL,
    remaining_amount DECIMAL(20,8) NOT NULL,
    expires_at       TIMESTAMPTZ NOT NULL,
    metadata         JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT chk_user_bonus_credits_initial_amount_nonnegative CHECK (initial_amount >= 0),
    CONSTRAINT chk_user_bonus_credits_remaining_amount_nonnegative CHECK (remaining_amount >= 0),
    CONSTRAINT chk_user_bonus_credits_remaining_lte_initial CHECK (remaining_amount <= initial_amount)
);

CREATE INDEX IF NOT EXISTS idx_user_bonus_credits_user_active
    ON user_bonus_credits(user_id, expires_at, id)
    WHERE remaining_amount > 0;

CREATE UNIQUE INDEX IF NOT EXISTS idx_user_bonus_credits_signup_bonus_once
    ON user_bonus_credits(user_id, source)
    WHERE source = 'signup_bonus';

INSERT INTO settings (key, value, updated_at)
VALUES
    ('signup_bonus_enabled', 'true', NOW()),
    ('signup_bonus_amount', '100', NOW()),
    ('signup_bonus_validity_days', '7', NOW())
ON CONFLICT (key) DO NOTHING;
