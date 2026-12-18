-- Disable new-user signup bonus grants by default.
-- Historical user_bonus_credits rows are preserved; this only affects future
-- registrations.

INSERT INTO settings (key, value, updated_at)
VALUES
    ('signup_bonus_enabled', 'false', NOW()),
    ('signup_bonus_amount', '0', NOW()),
    ('signup_bonus_validity_days', '0', NOW())
ON CONFLICT (key) DO UPDATE
SET value = EXCLUDED.value,
    updated_at = NOW();
