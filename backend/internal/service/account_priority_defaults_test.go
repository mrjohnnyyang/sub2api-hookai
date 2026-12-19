//go:build unit

package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNormalizeOpenAIAccountPriority(t *testing.T) {
	tests := []struct {
		name        string
		platform    string
		accountType string
		credentials map[string]any
		priority    int
		want        int
	}{
		{"omitted priority", PlatformOpenAI, AccountTypeOAuth, map[string]any{"plan_type": "plus"}, 0, 20},
		{"web default", PlatformOpenAI, AccountTypeOAuth, map[string]any{"plan_type": " Plus "}, 1, 20},
		{"import default", PlatformOpenAI, AccountTypeOAuth, map[string]any{"plan_type": "plus"}, 50, 20},
		{"legacy plan field", PlatformOpenAI, AccountTypeOAuth, map[string]any{"chatgpt_plan_type": "plus"}, 50, 20},
		{"custom priority", PlatformOpenAI, AccountTypeOAuth, map[string]any{"plan_type": "plus"}, 7, 7},
		{"previous Plus default", PlatformOpenAI, AccountTypeOAuth, map[string]any{"plan_type": "plus"}, 8, 20},
		{"already configured", PlatformOpenAI, AccountTypeOAuth, map[string]any{"plan_type": "plus"}, 20, 20},
		{"Pro import", PlatformOpenAI, AccountTypeOAuth, map[string]any{"plan_type": "pro"}, 50, 100},
		{"Pro 100 web", PlatformOpenAI, AccountTypeOAuth, map[string]any{"plan_type": "Pro_Lite"}, 1, 100},
		{"Pro 500 omitted", PlatformOpenAI, AccountTypeOAuth, map[string]any{"chatgpt_plan_type": "promax"}, 0, 100},
		{"Pro custom", PlatformOpenAI, AccountTypeOAuth, map[string]any{"plan_type": "pro"}, 7, 7},
		{"Business unchanged", PlatformOpenAI, AccountTypeOAuth, map[string]any{"plan_type": "self_serve_business_prolite"}, 1, 1},
		{"Free account", PlatformOpenAI, AccountTypeOAuth, map[string]any{"plan_type": "free"}, 1, 200},
		{"Free legacy plan", PlatformOpenAI, AccountTypeOAuth, map[string]any{"chatgpt_plan_type": " Free "}, 50, 200},
		{"Free imported priority", PlatformOpenAI, AccountTypeOAuth, map[string]any{"plan_type": "free"}, 8, 200},
		{"Free omitted priority", PlatformOpenAI, AccountTypeOAuth, map[string]any{"plan_type": "free"}, 0, 200},
		{"Free other platform", PlatformGrok, AccountTypeOAuth, map[string]any{"plan_type": "free"}, 1, 1},
		{"Free API key", PlatformOpenAI, AccountTypeAPIKey, map[string]any{"plan_type": "free"}, 1, 1},
		{"unknown plan", PlatformOpenAI, AccountTypeOAuth, nil, 1, 1},
		{"current plan wins", PlatformOpenAI, AccountTypeOAuth, map[string]any{"plan_type": "free", "chatgpt_plan_type": "plus"}, 1, 200},
		{"other platform", PlatformGrok, AccountTypeOAuth, map[string]any{"plan_type": "plus"}, 1, 1},
		{"API key", PlatformOpenAI, AccountTypeAPIKey, map[string]any{"plan_type": "plus"}, 1, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, normalizeOpenAIAccountPriority(tt.platform, tt.accountType, tt.credentials, tt.priority))
		})
	}
}

func TestCreateAccount_PlusPriorityDefaults(t *testing.T) {
	for _, priority := range []int{0, 1, 8, 20, 50} {
		repo := &openAIGPTPlusAccountRepoStub{}
		groups := &openAIGPTPlusGroupRepoStub{}
		admin := &adminServiceImpl{accountRepo: repo, groupRepo: groups}
		input := &CreateAccountInput{
			Name: "plus-import", Platform: PlatformOpenAI, Type: AccountTypeOAuth,
			Credentials: map[string]any{"access_token": "test-token", "plan_type": "plus"},
			Extra:       map[string]any{"privacy_mode": PrivacyModeTrainingOff},
			Priority:    priority, SkipDefaultGroupBind: true,
		}
		created, err := admin.CreateAccount(context.Background(), input)
		require.NoError(t, err)
		require.Equal(t, 20, created.Priority)
		require.Equal(t, 20, repo.createdAccount.Priority)
		require.Equal(t, priority, input.Priority, "creating must not rewrite caller input")

		created, err = NewAccountService(repo, groups, nil).Create(context.Background(), CreateAccountRequest{
			Name: "plus-import", Platform: PlatformOpenAI, Type: AccountTypeOAuth,
			Credentials: map[string]any{"access_token": "test-token", "plan_type": "plus"},
			Priority:    priority,
		})
		require.NoError(t, err)
		require.Equal(t, 20, created.Priority)
		require.Equal(t, 20, repo.createdAccount.Priority)
	}
}

func TestCreateAccount_FreePriorityDefaults(t *testing.T) {
	for _, priority := range []int{0, 1, 8, 50, 200} {
		repo := &openAIGPTPlusAccountRepoStub{}
		groups := &openAIGPTPlusGroupRepoStub{}
		admin := &adminServiceImpl{accountRepo: repo, groupRepo: groups}
		input := &CreateAccountInput{
			Name: "free-import", Platform: PlatformOpenAI, Type: AccountTypeOAuth,
			Credentials: map[string]any{"access_token": "test-token", "plan_type": "free"},
			Extra:       map[string]any{"privacy_mode": PrivacyModeTrainingOff},
			Priority:    priority, SkipDefaultGroupBind: true,
		}
		created, err := admin.CreateAccount(context.Background(), input)
		require.NoError(t, err)
		require.Equal(t, 200, created.Priority)
		require.Equal(t, 200, repo.createdAccount.Priority)
		require.Equal(t, priority, input.Priority)

		created, err = NewAccountService(repo, groups, nil).Create(context.Background(), CreateAccountRequest{
			Name: "free-import", Platform: PlatformOpenAI, Type: AccountTypeOAuth,
			Credentials: map[string]any{"access_token": "test-token", "plan_type": "free"},
			Priority:    priority,
		})
		require.NoError(t, err)
		require.Equal(t, 200, created.Priority)
		require.Equal(t, 200, repo.createdAccount.Priority)
	}
}

func TestCRSSync_FreePriorityDefaults(t *testing.T) {
	repo := newCRSLongContextAccountRepo()
	result := runCRSOpenAILongContextSync(t, repo, crsOpenAILongContextSource{
		collection: "openaiOAuthAccounts",
		credentials: map[string]any{"access_token": "test-token", "plan_type": "free"},
	})
	require.Len(t, result.Items, 1)
	require.Equal(t, "created", result.Items[0].Action)
	require.Equal(t, 200, repo.accounts["crs-openai-1"].Priority)
}

func TestUpdateAccount_PlusPriorityRemainsEditable(t *testing.T) {
	account := &Account{
		ID: 1, Name: "plus", Platform: PlatformOpenAI, Type: AccountTypeOAuth,
		Credentials: map[string]any{"access_token": "test-token", "plan_type": "plus"},
		Priority:    20,
	}
	repo := &openAIGPTPlusAccountRepoStub{accountsByIDForGet: map[int64]*Account{1: account}}
	admin := &adminServiceImpl{accountRepo: repo, groupRepo: &openAIGPTPlusGroupRepoStub{}}
	priority := 1
	updated, err := admin.UpdateAccount(context.Background(), 1, &UpdateAccountInput{Priority: &priority})
	require.NoError(t, err)
	require.Equal(t, 1, updated.Priority)
	updated, err = admin.UpdateAccount(context.Background(), 1, &UpdateAccountInput{Name: "renamed"})
	require.NoError(t, err)
	require.Equal(t, 1, updated.Priority, "editing other fields must preserve manual priority")
}
