-- Direct balance recharge grants GPT-Pro access without an expiry. Time-card
-- packages keep using their own bonus-credit expiry and must not be classified
-- as recent_recharge.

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
direct_balance_recharges AS (
    SELECT DISTINCT ON (po.user_id)
        po.user_id,
        'direct_balance' AS package_id,
        'Direct Balance Recharge' AS package_name,
        NULL::TIMESTAMPTZ AS expires_at
    FROM payment_orders po
    WHERE po.order_type = 'balance'
      AND po.status = 'COMPLETED'
      AND (
        po.provider_snapshot IS NULL
        OR NOT (po.provider_snapshot ? 'recharge_package')
      )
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
    FULL OUTER JOIN direct_balance_recharges rr ON rr.user_id = tc.user_id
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
    auto.user_id,
    g.id,
    'auto',
    auto.source,
    auto.package_id,
    auto.package_name,
    auto.expires_at,
    'migrated to direct balance/time-card GPT-Pro eligibility',
    NOW(),
    NOW()
FROM eligible_auto auto
CROSS JOIN gpt_pro_group g
WHERE auto.user_id IS NOT NULL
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
    ORDER BY CASE WHEN id = 8 THEN 0 ELSE 1 END, id
    LIMIT 1
),
active_time_cards AS (
    SELECT DISTINCT ON (ubc.user_id)
        ubc.user_id
    FROM user_bonus_credits ubc
    WHERE ubc.source LIKE 'payment_time_card:%'
      AND ubc.expires_at > NOW()
    ORDER BY ubc.user_id, ubc.expires_at DESC, ubc.id DESC
),
direct_balance_recharges AS (
    SELECT DISTINCT ON (po.user_id)
        po.user_id
    FROM payment_orders po
    WHERE po.order_type = 'balance'
      AND po.status = 'COMPLETED'
      AND (
        po.provider_snapshot IS NULL
        OR NOT (po.provider_snapshot ? 'recharge_package')
      )
    ORDER BY po.user_id, COALESCE(po.completed_at, po.paid_at, po.updated_at, po.created_at) DESC, po.id DESC
),
eligible_auto AS (
    SELECT user_id FROM active_time_cards
    UNION
    SELECT user_id FROM direct_balance_recharges
)
UPDATE paid_group_access_grants pag
SET
    expires_at = NOW(),
    notes = 'auto expired from paid eligibility',
    updated_at = NOW()
FROM gpt_pro_group g
WHERE pag.group_id = g.id
  AND pag.grant_type = 'auto'
  AND (pag.expires_at IS NULL OR pag.expires_at > NOW())
  AND NOT EXISTS (
    SELECT 1
    FROM eligible_auto e
    WHERE e.user_id = pag.user_id
  );

WITH gpt_pro_group AS (
    SELECT id
    FROM groups
    WHERE LOWER(name) IN ('gpt-pro', 'gpt pro')
      AND platform = 'openai'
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
        OR (pag.grant_type = 'auto' AND (pag.expires_at IS NULL OR pag.expires_at > NOW()))
      )
  );

WITH gpt_pro_group AS (
    SELECT id
    FROM groups
    WHERE LOWER(name) IN ('gpt-pro', 'gpt pro')
      AND platform = 'openai'
    ORDER BY CASE WHEN id = 8 THEN 0 ELSE 1 END, id
    LIMIT 1
)
DELETE FROM paid_group_access_grants pag
USING gpt_pro_group g
WHERE pag.group_id = g.id
  AND pag.grant_type = 'auto'
  AND pag.expires_at IS NOT NULL
  AND pag.expires_at <= NOW();
