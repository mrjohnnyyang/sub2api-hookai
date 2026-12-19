package migrations

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMigration239SetsOpenAIFreeAccountPriorityAndEnqueuesSchedulerRefresh(t *testing.T) {
	content, err := FS.ReadFile("239_set_openai_free_account_priority.sql")
	require.NoError(t, err)

	sql := string(content)
	require.Contains(t, sql, "SET priority = 200")
	require.Contains(t, sql, "a.deleted_at IS NULL")
	require.Contains(t, sql, "a.platform = 'openai'")
	require.Contains(t, sql, "a.type = 'oauth'")
	require.Contains(t, sql, "a.credentials->>'plan_type'")
	require.Contains(t, sql, "a.credentials->>'chatgpt_plan_type'")
	require.Contains(t, sql, "LOWER(COALESCE(")
	require.Contains(t, sql, "a.priority IS DISTINCT FROM 200")
	require.Contains(t, sql, "INSERT INTO scheduler_outbox")
	require.Contains(t, sql, "'account_changed'")
}
