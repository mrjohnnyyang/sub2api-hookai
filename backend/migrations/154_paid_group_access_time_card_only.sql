-- GPT-Pro automatic access is only granted by active time-card credits.
-- Direct balance recharges must not unlock GPT-Pro, otherwise a small recharge
-- plus manually granted balance can keep using the paid group indefinitely.

WITH gpt_pro_group AS (
    SELECT id
    FROM groups
    WHERE LOWER(name) IN ('gpt-pro', 'gpt pro')
      AND platform = 'openai'
      AND status = 'active'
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
      AND ubc.remaining_amount > 0
      AND ubc.expires_at > NOW()
    ORDER BY ubc.user_id, ubc.expires_at DESC, ubc.id DESC
),
updated AS (
    UPDATE paid_group_access_grants pag
    SET
        source = 'payment_time_card',
        package_id = tc.package_id,
        package_name = tc.package_name,
        expires_at = tc.expires_at,
        notes = 'auto synced from active time-card eligibility',
        updated_at = NOW()
    FROM gpt_pro_group g
    JOIN active_time_cards tc ON TRUE
    WHERE pag.group_id = g.id
      AND pag.user_id = tc.user_id
      AND pag.grant_type = 'auto'
    RETURNING pag.user_id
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
    tc.user_id,
    g.id,
    'auto',
    'payment_time_card',
    tc.package_id,
    tc.package_name,
    tc.expires_at,
    'auto synced from active time-card eligibility',
    NOW(),
    NOW()
FROM active_time_cards tc
CROSS JOIN gpt_pro_group g
WHERE NOT EXISTS (
    SELECT 1
    FROM updated u
    WHERE u.user_id = tc.user_id
)
ON CONFLICT (user_id, group_id, grant_type)
DO UPDATE SET
    source = EXCLUDED.source,
    package_id = EXCLUDED.package_id,
    package_name = EXCLUDED.package_name,
    expires_at = EXCLUDED.expires_at,
    notes = EXCLUDED.notes,
    updated_at = NOW();

WITH gpt_pro_group AS (
    SELECT id
    FROM groups
    WHERE LOWER(name) IN ('gpt-pro', 'gpt pro')
      AND platform = 'openai'
      AND status = 'active'
    ORDER BY CASE WHEN id = 8 THEN 0 ELSE 1 END, id
    LIMIT 1
),
active_time_cards AS (
    SELECT DISTINCT ubc.user_id
    FROM user_bonus_credits ubc
    WHERE ubc.source LIKE 'payment_time_card:%'
      AND ubc.remaining_amount > 0
      AND ubc.expires_at > NOW()
)
UPDATE paid_group_access_grants pag
SET
    expires_at = NOW(),
    notes = 'auto expired: GPT-Pro auto access now requires an active time-card credit',
    updated_at = NOW()
FROM gpt_pro_group g
WHERE pag.group_id = g.id
  AND pag.grant_type = 'auto'
  AND (pag.expires_at IS NULL OR pag.expires_at > NOW())
  AND NOT EXISTS (
    SELECT 1
    FROM active_time_cards tc
    WHERE tc.user_id = pag.user_id
  );

WITH gpt_pro_group AS (
    SELECT id
    FROM groups
    WHERE LOWER(name) IN ('gpt-pro', 'gpt pro')
      AND platform = 'openai'
      AND status = 'active'
    ORDER BY CASE WHEN id = 8 THEN 0 ELSE 1 END, id
    LIMIT 1
)
INSERT INTO user_allowed_groups (user_id, group_id, created_at)
SELECT pag.user_id, pag.group_id, NOW()
FROM paid_group_access_grants pag
JOIN gpt_pro_group g ON g.id = pag.group_id
WHERE pag.grant_type = 'manual'
   OR (pag.grant_type = 'auto' AND pag.expires_at > NOW())
ON CONFLICT (user_id, group_id) DO NOTHING;

WITH gpt_pro_group AS (
    SELECT id
    FROM groups
    WHERE LOWER(name) IN ('gpt-pro', 'gpt pro')
      AND platform = 'openai'
      AND status = 'active'
    ORDER BY CASE WHEN id = 8 THEN 0 ELSE 1 END, id
    LIMIT 1
)
DELETE FROM user_allowed_groups uag
USING gpt_pro_group g
WHERE uag.group_id = g.id
  AND EXISTS (
    SELECT 1
    FROM paid_group_access_grants known
    WHERE known.user_id = uag.user_id
      AND known.group_id = uag.group_id
  )
  AND NOT EXISTS (
    SELECT 1
    FROM paid_group_access_grants pag
    WHERE pag.user_id = uag.user_id
      AND pag.group_id = uag.group_id
      AND (
        pag.grant_type = 'manual'
        OR (pag.grant_type = 'auto' AND pag.expires_at > NOW())
      )
  );

WITH gpt_pro_group AS (
    SELECT id
    FROM groups
    WHERE LOWER(name) IN ('gpt-pro', 'gpt pro')
      AND platform = 'openai'
      AND status = 'active'
    ORDER BY CASE WHEN id = 8 THEN 0 ELSE 1 END, id
    LIMIT 1
)
DELETE FROM paid_group_access_grants pag
USING gpt_pro_group g
WHERE pag.group_id = g.id
  AND pag.grant_type = 'auto'
  AND pag.expires_at IS NOT NULL
  AND pag.expires_at <= NOW();
