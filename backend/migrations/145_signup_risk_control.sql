CREATE TABLE IF NOT EXISTS signup_risk_events (
    id                 BIGSERIAL PRIMARY KEY,
    user_id            BIGINT REFERENCES users(id) ON DELETE SET NULL,
    email              VARCHAR(255) NOT NULL,
    email_domain       VARCHAR(255) NOT NULL,
    client_ip          VARCHAR(64) NOT NULL DEFAULT '',
    device_fingerprint VARCHAR(128) NOT NULL DEFAULT '',
    signup_source      VARCHAR(50) NOT NULL DEFAULT 'email',
    decision           VARCHAR(50) NOT NULL DEFAULT 'bonus_granted',
    reasons            TEXT NOT NULL DEFAULT '[]',
    bonus_granted      BOOLEAN NOT NULL DEFAULT false,
    created_at         TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_signup_risk_events_created_at
    ON signup_risk_events(created_at DESC);

CREATE INDEX IF NOT EXISTS idx_signup_risk_events_client_ip_bonus
    ON signup_risk_events(client_ip)
    WHERE bonus_granted = true AND client_ip <> '';

CREATE INDEX IF NOT EXISTS idx_signup_risk_events_device_bonus
    ON signup_risk_events(device_fingerprint)
    WHERE bonus_granted = true AND device_fingerprint <> '';

CREATE INDEX IF NOT EXISTS idx_signup_risk_events_domain_bonus
    ON signup_risk_events(email_domain)
    WHERE bonus_granted = true;

INSERT INTO settings (key, value, updated_at)
VALUES
    ('signup_risk_control_enabled', 'true', NOW()),
    ('signup_risk_email_domain_blacklist', '["pingmx.com","pinmx.net","ifcoat.com","bseee.okcx.edu.rs","bscse.okcx.edu.rs","kisass.ccwu.cc","aniimate.net","animateany.com","gettranslation.app","hitzcart.com","doreact.com","googxs.com","ibymail.com","mediaholy.com","student.nondon.store","usa.priyo.edu.pl"]', NOW()),
    ('signup_risk_email_domain_once_allowlist', '["qq.com","gmail.com","163.com","126.com","outlook.com","hotmail.com","icloud.com","foxmail.com","live.com","msn.com","yahoo.com","yeah.net"]', NOW()),
    ('signup_risk_block_bonus_on_repeated_ip', 'true', NOW()),
    ('signup_risk_block_bonus_on_repeated_device', 'true', NOW()),
    ('signup_risk_block_bonus_on_repeated_domain', 'true', NOW())
ON CONFLICT (key) DO NOTHING;

INSERT INTO signup_risk_events (
    user_id,
    email,
    email_domain,
    client_ip,
    device_fingerprint,
    signup_source,
    decision,
    reasons,
    bonus_granted,
    created_at
)
SELECT
    u.id,
    lower(u.email),
    lower(split_part(u.email, '@', 2)),
    '',
    '',
    COALESCE(NULLIF(u.signup_source, ''), 'email'),
    'legacy_bonus_granted',
    '[]',
    true,
    b.created_at
FROM user_bonus_credits b
JOIN users u ON u.id = b.user_id
WHERE b.source = 'signup_bonus'
  AND b.initial_amount > 0
  AND u.deleted_at IS NULL
  AND NOT EXISTS (
      SELECT 1
      FROM signup_risk_events e
      WHERE e.user_id = u.id
        AND e.bonus_granted = true
  );
