-- Metadata for paid/manual access to standard exclusive groups such as GPT-Pro.
-- user_allowed_groups remains the runtime authorization table; this table records
-- why the access exists and when automatic access should expire.

CREATE TABLE IF NOT EXISTS paid_group_access_grants (
    id           BIGSERIAL PRIMARY KEY,
    user_id      BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    group_id     BIGINT NOT NULL REFERENCES groups(id) ON DELETE CASCADE,
    grant_type   VARCHAR(20) NOT NULL,
    source       VARCHAR(50) NOT NULL,
    package_id   VARCHAR(100),
    package_name VARCHAR(255),
    expires_at   TIMESTAMPTZ,
    notes        TEXT,
    created_by   BIGINT REFERENCES users(id) ON DELETE SET NULL,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT chk_paid_group_access_grant_type CHECK (grant_type IN ('auto', 'manual')),
    CONSTRAINT chk_paid_group_access_source CHECK (source IN ('payment_time_card', 'recent_recharge', 'manual'))
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_paid_group_access_grants_user_group_type
    ON paid_group_access_grants(user_id, group_id, grant_type);

CREATE INDEX IF NOT EXISTS idx_paid_group_access_grants_group_type_expires
    ON paid_group_access_grants(group_id, grant_type, expires_at);

CREATE INDEX IF NOT EXISTS idx_paid_group_access_grants_user
    ON paid_group_access_grants(user_id);

-- Seed metadata for existing GPT-Pro grants. Users that still match automatic
-- payment eligibility are marked auto; the rest are preserved as manual grants
-- so this migration never removes existing access.
WITH gpt_pro_group AS (
    SELECT id
    FROM groups
    WHERE LOWER(name) IN ('gpt-pro', 'gpt pro')
      AND platform = 'openai'
    ORDER BY CASE WHEN id = 8 THEN 0 ELSE 1 END, id
    LIMIT 1
),
active_time_cards AS (
    SELECT DISTINCT ON (ubc.user_id)
        ubc.user_id,
        COALESCE(NULLIF(ubc.metadata->>'package_id', ''), 'time_card') AS package_id,
        COALESCE(NULLIF(ubc.metadata->>'package_name', ''), 'Time Card') AS package_name,
        ubc.expires_at
    FROM user_bonus_credits ubc
    WHERE ubc.source LIKE 'payment_time_card:%'
      AND ubc.expires_at > NOW()
    ORDER BY ubc.user_id, ubc.expires_at DESC, ubc.id DESC
),
recent_recharges AS (
    SELECT DISTINCT ON (po.user_id)
        po.user_id,
        COALESCE(NULLIF(po.provider_snapshot->'recharge_package'->>'id', ''), 'recent_recharge') AS package_id,
        COALESCE(
            NULLIF(po.provider_snapshot->'recharge_package'->>'name', ''),
            NULLIF(po.provider_snapshot->'recharge_package'->>'product_name', ''),
            'Recent Recharge'
        ) AS package_name,
        COALESCE(po.completed_at, po.paid_at, po.updated_at, po.created_at) + INTERVAL '7 days' AS expires_at
    FROM payment_orders po
    WHERE po.order_type = 'balance'
      AND po.status = 'COMPLETED'
      AND COALESCE(po.completed_at, po.paid_at, po.updated_at, po.created_at) >= NOW() - INTERVAL '7 days'
    ORDER BY po.user_id, COALESCE(po.completed_at, po.paid_at, po.updated_at, po.created_at) DESC, po.id DESC
),
eligible_auto AS (
    SELECT
        COALESCE(tc.user_id, rr.user_id) AS user_id,
        CASE WHEN tc.user_id IS NOT NULL THEN 'payment_time_card' ELSE 'recent_recharge' END AS source,
        COALESCE(tc.package_id, rr.package_id) AS package_id,
        COALESCE(tc.package_name, rr.package_name) AS package_name,
        COALESCE(tc.expires_at, rr.expires_at) AS expires_at
    FROM active_time_cards tc
    FULL OUTER JOIN recent_recharges rr ON rr.user_id = tc.user_id
),
existing_gpt_pro_access AS (
    SELECT uag.user_id, uag.group_id
    FROM user_allowed_groups uag
    JOIN gpt_pro_group g ON g.id = uag.group_id
)
INSERT INTO paid_group_access_grants (
    user_id,
    group_id,
    grant_type,
    source,
    package_id,
    package_name,
    expires_at,
    notes,
    created_at,
    updated_at
)
SELECT
    access.user_id,
    access.group_id,
    CASE WHEN auto.user_id IS NOT NULL THEN 'auto' ELSE 'manual' END,
    COALESCE(auto.source, 'manual'),
    auto.package_id,
    auto.package_name,
    auto.expires_at,
    CASE
        WHEN auto.user_id IS NOT NULL THEN 'seeded from existing GPT-Pro paid eligibility'
        ELSE 'seeded from existing GPT-Pro access'
    END,
    NOW(),
    NOW()
FROM existing_gpt_pro_access access
LEFT JOIN eligible_auto auto ON auto.user_id = access.user_id
ON CONFLICT (user_id, group_id, grant_type) DO NOTHING;
