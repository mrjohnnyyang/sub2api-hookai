-- Time-card payment fulfillment uses user_bonus_credits with source
-- payment_time_card:<order_id>. This partial unique index makes webhook retries
-- and manual fulfillment idempotent without affecting signup_bonus rows.

CREATE UNIQUE INDEX IF NOT EXISTS idx_user_bonus_credits_payment_time_card_once
    ON user_bonus_credits(user_id, source)
    WHERE source LIKE 'payment_time_card:%';
