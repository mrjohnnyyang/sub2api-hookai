-- Track paid balance recharge credit separately from users.balance so GPT-Pro
-- auto access can be based on remaining paid recharge value, not manually
-- granted/admin balance.

CREATE TABLE IF NOT EXISTS paid_balance_credits (
    id               BIGSERIAL PRIMARY KEY,
    user_id          BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    order_id         BIGINT NOT NULL REFERENCES payment_orders(id) ON DELETE CASCADE,
    initial_amount   DECIMAL(20,8) NOT NULL,
    remaining_amount DECIMAL(20,8) NOT NULL,
    credited_at      TIMESTAMPTZ NOT NULL,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT chk_paid_balance_credits_initial_nonnegative CHECK (initial_amount >= 0),
    CONSTRAINT chk_paid_balance_credits_remaining_nonnegative CHECK (remaining_amount >= 0),
    CONSTRAINT chk_paid_balance_credits_remaining_lte_initial CHECK (remaining_amount <= initial_amount)
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_paid_balance_credits_order
    ON paid_balance_credits(order_id);

CREATE INDEX IF NOT EXISTS idx_paid_balance_credits_user_remaining
    ON paid_balance_credits(user_id, credited_at, id)
    WHERE remaining_amount > 0;

WITH direct_balance_orders AS (
    SELECT
        po.id AS order_id,
        po.user_id,
        po.amount::numeric AS amount,
        COALESCE(po.completed_at, po.paid_at, po.updated_at, po.created_at) AS credited_at
    FROM payment_orders po
    WHERE po.order_type = 'balance'
      AND po.status IN ('COMPLETED', 'PARTIALLY_REFUNDED')
      AND po.amount > 0
      AND (
        po.provider_snapshot IS NULL
        OR NOT (po.provider_snapshot ? 'recharge_package')
      )
),
usage_after_first_recharge AS (
    SELECT
        ul.user_id,
        COALESCE(SUM(ul.actual_cost), 0)::numeric AS usage_total
    FROM usage_logs ul
    JOIN (
        SELECT user_id, MIN(credited_at) AS first_credited_at
        FROM direct_balance_orders
        GROUP BY user_id
    ) first_direct ON first_direct.user_id = ul.user_id
    WHERE ul.subscription_id IS NULL
      AND ul.created_at >= first_direct.first_credited_at
    GROUP BY ul.user_id
),
bonus_consumed_after_first_recharge AS (
    SELECT
        ubc.user_id,
        COALESCE(SUM(ubc.initial_amount - ubc.remaining_amount), 0)::numeric AS consumed_total
    FROM user_bonus_credits ubc
    JOIN (
        SELECT user_id, MIN(credited_at) AS first_credited_at
        FROM direct_balance_orders
        GROUP BY user_id
    ) first_direct ON first_direct.user_id = ubc.user_id
    WHERE ubc.created_at >= first_direct.first_credited_at
    GROUP BY ubc.user_id
),
balance_refunds_after_first_recharge AS (
    SELECT
        rc.used_by AS user_id,
        COALESCE(SUM(-rc.value), 0)::numeric AS refund_total
    FROM redeem_codes rc
    JOIN (
        SELECT user_id, MIN(credited_at) AS first_credited_at
        FROM direct_balance_orders
        GROUP BY user_id
    ) first_direct ON first_direct.user_id = rc.used_by
    WHERE rc.used_by IS NOT NULL
      AND rc.type IN ('balance', 'admin_balance')
      AND rc.value < 0
      AND COALESCE(rc.used_at, rc.created_at) >= first_direct.first_credited_at
    GROUP BY rc.used_by
),
user_paid_remaining AS (
    SELECT
        d.user_id,
        LEAST(
            GREATEST(u.balance::numeric, 0),
            GREATEST(
                SUM(d.amount)
                - GREATEST(
                    COALESCE(MAX(usage_after.usage_total), 0)
                    - COALESCE(MAX(bonus_after.consumed_total), 0),
                    0
                  )
                - COALESCE(MAX(refunds_after.refund_total), 0),
                0
            )
        ) AS remaining_total
    FROM direct_balance_orders d
    JOIN users u ON u.id = d.user_id
    LEFT JOIN usage_after_first_recharge usage_after ON usage_after.user_id = d.user_id
    LEFT JOIN bonus_consumed_after_first_recharge bonus_after ON bonus_after.user_id = d.user_id
    LEFT JOIN balance_refunds_after_first_recharge refunds_after ON refunds_after.user_id = d.user_id
    GROUP BY d.user_id, u.balance
),
order_allocations AS (
    SELECT
        d.user_id,
        d.order_id,
        d.amount,
        d.credited_at,
        GREATEST(
            LEAST(
                d.amount,
                upr.remaining_total
                - COALESCE(
                    SUM(d.amount) OVER (
                        PARTITION BY d.user_id
                        ORDER BY d.credited_at DESC, d.order_id DESC
                        ROWS BETWEEN UNBOUNDED PRECEDING AND 1 PRECEDING
                    ),
                    0
                  )
            ),
            0
        ) AS remaining_amount
    FROM direct_balance_orders d
    JOIN user_paid_remaining upr ON upr.user_id = d.user_id
)
INSERT INTO paid_balance_credits (
    user_id,
    order_id,
    initial_amount,
    remaining_amount,
    credited_at,
    created_at,
    updated_at
)
SELECT
    user_id,
    order_id,
    amount,
    remaining_amount,
    credited_at,
    NOW(),
    NOW()
FROM order_allocations
ON CONFLICT (order_id)
DO UPDATE SET
    user_id = EXCLUDED.user_id,
    initial_amount = EXCLUDED.initial_amount,
    remaining_amount = LEAST(paid_balance_credits.remaining_amount, EXCLUDED.remaining_amount),
    credited_at = EXCLUDED.credited_at,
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
paid_balance_recharges AS (
    SELECT DISTINCT ON (pbc.user_id)
        pbc.user_id,
        'paid_balance' AS package_id,
        'Paid Balance Recharge' AS package_name,
        NULL::TIMESTAMPTZ AS expires_at
    FROM paid_balance_credits pbc
    WHERE pbc.remaining_amount > 0
    ORDER BY pbc.user_id, pbc.credited_at DESC, pbc.id DESC
),
eligible_auto AS (
    SELECT
        tc.user_id,
        'payment_time_card' AS source,
        tc.package_id,
        tc.package_name,
        tc.expires_at
    FROM active_time_cards tc
    UNION ALL
    SELECT
        pbr.user_id,
        'recent_recharge' AS source,
        pbr.package_id,
        pbr.package_name,
        pbr.expires_at
    FROM paid_balance_recharges pbr
    WHERE NOT EXISTS (
        SELECT 1
        FROM active_time_cards tc
        WHERE tc.user_id = pbr.user_id
    )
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
    e.user_id,
    g.id,
    'auto',
    e.source,
    e.package_id,
    e.package_name,
    e.expires_at,
    'auto synced from paid balance/time-card eligibility',
    NOW(),
    NOW()
FROM eligible_auto e
CROSS JOIN gpt_pro_group g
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
),
paid_balance_recharges AS (
    SELECT DISTINCT pbc.user_id
    FROM paid_balance_credits pbc
    WHERE pbc.remaining_amount > 0
),
eligible_auto AS (
    SELECT user_id FROM active_time_cards
    UNION
    SELECT user_id FROM paid_balance_recharges
)
UPDATE paid_group_access_grants pag
SET
    expires_at = NOW(),
    notes = 'auto expired: GPT-Pro auto access requires active time-card or remaining paid balance credit',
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
      AND status = 'active'
    ORDER BY CASE WHEN id = 8 THEN 0 ELSE 1 END, id
    LIMIT 1
)
INSERT INTO user_allowed_groups (user_id, group_id, created_at)
SELECT pag.user_id, pag.group_id, NOW()
FROM paid_group_access_grants pag
JOIN gpt_pro_group g ON g.id = pag.group_id
WHERE pag.grant_type = 'manual'
   OR (pag.grant_type = 'auto' AND (pag.expires_at IS NULL OR pag.expires_at > NOW()))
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
        OR (pag.grant_type = 'auto' AND (pag.expires_at IS NULL OR pag.expires_at > NOW()))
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
