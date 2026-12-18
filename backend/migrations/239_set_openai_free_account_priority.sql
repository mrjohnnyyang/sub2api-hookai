-- Free OpenAI OAuth accounts are scheduled after paid accounts by default.
-- Account priority is an account-level setting; keep the change and its
-- scheduler invalidation in one transaction so running instances refresh
-- their snapshots after the migration commits.
WITH updated AS (
    UPDATE accounts AS a
    SET priority = 200,
        updated_at = NOW()
    WHERE a.deleted_at IS NULL
      AND a.platform = 'openai'
      AND a.type = 'oauth'
      AND LOWER(COALESCE(
          NULLIF(BTRIM(a.credentials->>'plan_type'), ''),
          NULLIF(BTRIM(a.credentials->>'chatgpt_plan_type'), '')
      )) = 'free'
      AND a.priority IS DISTINCT FROM 200
    RETURNING a.id
)
INSERT INTO scheduler_outbox (event_type, account_id)
SELECT 'account_changed', id
FROM updated;
