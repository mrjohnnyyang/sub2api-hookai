
package repository

import (
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestFilterSchedulerExtraPreservesHookAIIQCheck(t *testing.T) {
	iq := map[string]any{
		"status": "normal",
		"label":  "不降智",
		"model":  "gpt-6.3-astra",
	}
	filtered := filterSchedulerExtra(map[string]any{
		service.AccountExtraHookAIIQCheckKey: iq,
		"unrelated_custom_key":               "drop-me",
	})
	require.NotNil(t, filtered)
	require.Equal(t, iq, filtered[service.AccountExtraHookAIIQCheckKey])
	_, hasUnrelated := filtered["unrelated_custom_key"]
	require.False(t, hasUnrelated)
}

func TestFilterSchedulerCredentialsPreservesPlanTypes(t *testing.T) {
	filtered := filterSchedulerCredentials(map[string]any{
		"plan_type":         "free",
		"chatgpt_plan_type": "plus",
		"access_token":      "secret-should-drop",
	})
	require.NotNil(t, filtered)
	require.Equal(t, "free", filtered["plan_type"])
	require.Equal(t, "plus", filtered["chatgpt_plan_type"])
	_, hasToken := filtered["access_token"]
	require.False(t, hasToken)
}
