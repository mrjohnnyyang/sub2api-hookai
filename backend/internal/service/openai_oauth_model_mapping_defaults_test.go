//go:build unit

package service

import (
	"context"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	"github.com/stretchr/testify/require"
)

type openAIGPTPlusAccountRepoStub struct {
	mockAccountRepoForGemini
	createdAccount     *Account
	bindGroupCalls     []int64
	bulkUpdates        []AccountBulkUpdate
	bulkUpdateIDs      [][]int64
	accountsByIDForGet map[int64]*Account
}

func (r *openAIGPTPlusAccountRepoStub) Create(_ context.Context, account *Account) error {
	r.createdAccount = account
	account.ID = 100
	return nil
}

func (r *openAIGPTPlusAccountRepoStub) Update(_ context.Context, account *Account) error {
	r.createdAccount = account
	return nil
}

func (r *openAIGPTPlusAccountRepoStub) GetByIDs(_ context.Context, ids []int64) ([]*Account, error) {
	out := make([]*Account, 0, len(ids))
	for _, id := range ids {
		if account := r.accountsByIDForGet[id]; account != nil {
			out = append(out, account)
		}
	}
	return out, nil
}

func (r *openAIGPTPlusAccountRepoStub) GetByID(_ context.Context, id int64) (*Account, error) {
	if account := r.accountsByIDForGet[id]; account != nil {
		return account, nil
	}
	return nil, ErrAccountNotFound
}

func (r *openAIGPTPlusAccountRepoStub) BindGroups(_ context.Context, accountID int64, _ []int64) error {
	r.bindGroupCalls = append(r.bindGroupCalls, accountID)
	return nil
}

func (r *openAIGPTPlusAccountRepoStub) BulkUpdate(_ context.Context, ids []int64, updates AccountBulkUpdate) (int64, error) {
	r.bulkUpdateIDs = append(r.bulkUpdateIDs, append([]int64(nil), ids...))
	r.bulkUpdates = append(r.bulkUpdates, updates)
	return int64(len(ids)), nil
}

type openAIGPTPlusGroupRepoStub struct {
	groups map[int64]*Group
}

func (r *openAIGPTPlusGroupRepoStub) Create(context.Context, *Group) error { return nil }
func (r *openAIGPTPlusGroupRepoStub) GetByID(_ context.Context, id int64) (*Group, error) {
	if group := r.groups[id]; group != nil {
		return group, nil
	}
	return nil, ErrGroupNotFound
}
func (r *openAIGPTPlusGroupRepoStub) GetByIDLite(ctx context.Context, id int64) (*Group, error) {
	return r.GetByID(ctx, id)
}
func (r *openAIGPTPlusGroupRepoStub) Update(context.Context, *Group) error { return nil }
func (r *openAIGPTPlusGroupRepoStub) Delete(context.Context, int64) error  { return nil }
func (r *openAIGPTPlusGroupRepoStub) DeleteCascade(context.Context, int64) ([]int64, error) {
	return nil, nil
}
func (r *openAIGPTPlusGroupRepoStub) List(context.Context, pagination.PaginationParams) ([]Group, *pagination.PaginationResult, error) {
	return nil, nil, nil
}
func (r *openAIGPTPlusGroupRepoStub) ListWithFilters(context.Context, pagination.PaginationParams, string, string, string, *bool) ([]Group, *pagination.PaginationResult, error) {
	return nil, nil, nil
}
func (r *openAIGPTPlusGroupRepoStub) ListActive(context.Context) ([]Group, error) { return nil, nil }
func (r *openAIGPTPlusGroupRepoStub) ListActiveByPlatform(context.Context, string) ([]Group, error) {
	return nil, nil
}
func (r *openAIGPTPlusGroupRepoStub) ExistsByName(context.Context, string) (bool, error) {
	return false, nil
}
func (r *openAIGPTPlusGroupRepoStub) GetAccountCount(context.Context, int64) (int64, int64, error) {
	return 0, 0, nil
}
func (r *openAIGPTPlusGroupRepoStub) DeleteAccountGroupsByGroupID(context.Context, int64) (int64, error) {
	return 0, nil
}
func (r *openAIGPTPlusGroupRepoStub) GetAccountIDsByGroupIDs(context.Context, []int64) ([]int64, error) {
	return nil, nil
}
func (r *openAIGPTPlusGroupRepoStub) BindAccountsToGroup(context.Context, int64, []int64) error {
	return nil
}
func (r *openAIGPTPlusGroupRepoStub) UpdateSortOrders(context.Context, []GroupSortOrderUpdate) error {
	return nil
}

func TestCreateAccount_OpenAIOAuthGPTPlusAddsSafeMapping(t *testing.T) {
	accountRepo := &openAIGPTPlusAccountRepoStub{}
	groupRepo := &openAIGPTPlusGroupRepoStub{
		groups: map[int64]*Group{
			5: {ID: 5, Name: "GPT Plus", Platform: PlatformOpenAI, Status: StatusActive},
		},
	}
	svc := &adminServiceImpl{accountRepo: accountRepo, groupRepo: groupRepo}

	account, err := svc.CreateAccount(context.Background(), &CreateAccountInput{
		Name:     "openai-oauth",
		Platform: PlatformOpenAI,
		Type:     AccountTypeOAuth,
		Credentials: map[string]any{
			"access_token": "access-token",
			"model_mapping": map[string]any{
				"custom-model": "custom-target",
				"gpt-5.4":      "gpt-5.4",
			},
		},
		GroupIDs:              []int64{5},
		SkipMixedChannelCheck: true,
	})

	require.NoError(t, err)
	require.NotNil(t, account)
	require.Same(t, account, accountRepo.createdAccount)
	mapping, ok := account.Credentials["model_mapping"].(map[string]any)
	require.True(t, ok)
	require.Equal(t, "custom-target", mapping["custom-model"])
	require.Equal(t, "gpt-5.6-sol", mapping["gpt-5.4"])
	require.Equal(t, "gpt-5.6-sol", mapping["gpt-5.3-codex"])
	require.Equal(t, "gpt-5.6-sol", mapping["gpt-5.1-codex-mini"])
	require.Equal(t, "gpt-5.6-sol", mapping["gpt-5.1-codex-max"])
	require.Equal(t, "gpt-5.5", mapping["gpt-5.5"])
	require.Equal(t, "gpt-5.6", mapping["gpt-5.6"])
	require.Equal(t, "gpt-5.6-sol", mapping["gpt-5.6-sol"])
	require.Equal(t, "gpt-5.6-terra", mapping["gpt-5.6-terra"])
	require.Equal(t, "gpt-5.6-luna", mapping["gpt-5.6-luna"])
	require.Equal(t, "gpt-5.4-mini", mapping["gpt-5.4-mini"])
	require.Equal(t, "codex-auto-review", mapping["codex-auto-review"])
	require.Equal(t, "gpt-image-2", mapping["gpt-image-2"])
}

func TestCreateAccount_OpenAIOAuthGPTProAddsSafeMapping(t *testing.T) {
	accountRepo := &openAIGPTPlusAccountRepoStub{}
	groupRepo := &openAIGPTPlusGroupRepoStub{
		groups: map[int64]*Group{
			8: {ID: 8, Name: "GPT-Pro", Platform: PlatformOpenAI, Status: StatusActive},
		},
	}
	svc := &adminServiceImpl{accountRepo: accountRepo, groupRepo: groupRepo}

	account, err := svc.CreateAccount(context.Background(), &CreateAccountInput{
		Name:     "openai-pro-oauth",
		Platform: PlatformOpenAI,
		Type:     AccountTypeOAuth,
		Credentials: map[string]any{
			"access_token": "access-token",
			"model_mapping": map[string]any{
				"gpt-5.2":       "gpt-5.2",
				"gpt-5.3-codex": "gpt-5.3-codex",
				"gpt-5.4":       "gpt-5.4",
			},
		},
		GroupIDs:              []int64{8},
		SkipMixedChannelCheck: true,
	})

	require.NoError(t, err)
	require.NotNil(t, account)
	mapping, ok := account.Credentials["model_mapping"].(map[string]any)
	require.True(t, ok)
	require.Equal(t, "gpt-5.6-sol", mapping["gpt-5.2"])
	require.Equal(t, "gpt-5.6-sol", mapping["gpt-5.1-codex"])
	require.Equal(t, "gpt-5.6-sol", mapping["gpt-5.1-codex-mini"])
	require.Equal(t, "gpt-5.6-sol", mapping["gpt-5.2-codex"])
	require.Equal(t, "gpt-5.6-sol", mapping["gpt-5.3-codex"])
	require.Equal(t, "gpt-5.6-sol", mapping["gpt-5.4"])
	require.Equal(t, "gpt-5.4-mini", mapping["gpt-5.4-mini"])
}

func TestUpdateAccount_OpenAIOAuthGPTProAddsSafeMapping(t *testing.T) {
	account := &Account{
		ID:       1,
		Platform: PlatformOpenAI,
		Type:     AccountTypeOAuth,
		Credentials: map[string]any{
			"access_token": "access-token",
			"model_mapping": map[string]any{
				"gpt-5.4": "gpt-5.4",
			},
		},
		GroupIDs: []int64{8},
	}
	accountRepo := &openAIGPTPlusAccountRepoStub{
		accountsByIDForGet: map[int64]*Account{account.ID: account},
	}
	groupRepo := &openAIGPTPlusGroupRepoStub{
		groups: map[int64]*Group{
			8: {ID: 8, Name: "GPT-Pro", Platform: PlatformOpenAI, Status: StatusActive},
		},
	}
	svc := &adminServiceImpl{accountRepo: accountRepo, groupRepo: groupRepo}

	updated, err := svc.UpdateAccount(context.Background(), account.ID, &UpdateAccountInput{})

	require.NoError(t, err)
	require.NotNil(t, updated)
	mapping, ok := updated.Credentials["model_mapping"].(map[string]any)
	require.True(t, ok)
	require.Equal(t, "gpt-5.6-sol", mapping["gpt-5.4"])
	require.Equal(t, "gpt-5.6", mapping["gpt-5.6"])
	require.Equal(t, "gpt-5.6-sol", mapping["gpt-5.6-sol"])
}

func TestCreateAccount_OpenAIOAuthRefreshOnlyStartsQuarantined(t *testing.T) {
	accountRepo := &openAIGPTPlusAccountRepoStub{}
	groupRepo := &openAIGPTPlusGroupRepoStub{}
	svc := &adminServiceImpl{accountRepo: accountRepo, groupRepo: groupRepo}

	account, err := svc.CreateAccount(context.Background(), &CreateAccountInput{
		Name:                 "openai-refresh-only",
		Platform:             PlatformOpenAI,
		Type:                 AccountTypeOAuth,
		Credentials:          map[string]any{"refresh_token": "refresh-token"},
		SkipDefaultGroupBind: true,
	})

	require.NoError(t, err)
	require.NotNil(t, account)
	require.False(t, account.Schedulable)
	require.True(t, isOpenAIOAuthCredentialValidationPending(account))
	require.Same(t, account, accountRepo.createdAccount)
}

func TestCreateAccount_OpenAIOAuthWithoutTokensIsRejected(t *testing.T) {
	accountRepo := &openAIGPTPlusAccountRepoStub{}
	groupRepo := &openAIGPTPlusGroupRepoStub{}
	svc := &adminServiceImpl{accountRepo: accountRepo, groupRepo: groupRepo}

	account, err := svc.CreateAccount(context.Background(), &CreateAccountInput{
		Name:                 "openai-missing-tokens",
		Platform:             PlatformOpenAI,
		Type:                 AccountTypeOAuth,
		Credentials:          map[string]any{},
		SkipDefaultGroupBind: true,
	})

	require.EqualError(t, err, "openai oauth account requires access_token or refresh_token")
	require.Nil(t, account)
	require.Nil(t, accountRepo.createdAccount)
}

func TestAccountServiceCreate_OpenAIOAuthGPTPlusAddsSafeMapping(t *testing.T) {
	accountRepo := &openAIGPTPlusAccountRepoStub{}
	groupRepo := &openAIGPTPlusGroupRepoStub{
		groups: map[int64]*Group{
			5: {ID: 5, Name: "GPT Plus", Platform: PlatformOpenAI, Status: StatusActive},
		},
	}
	svc := NewAccountService(accountRepo, groupRepo, nil)

	account, err := svc.Create(context.Background(), CreateAccountRequest{
		Name:     "openai-oauth",
		Platform: PlatformOpenAI,
		Type:     AccountTypeOAuth,
		Credentials: map[string]any{
			"model_mapping": map[string]any{
				"gpt-5.3-codex": "gpt-5.3-codex",
			},
		},
		GroupIDs: []int64{5},
	})

	require.NoError(t, err)
	require.NotNil(t, account)
	mapping, ok := account.Credentials["model_mapping"].(map[string]any)
	require.True(t, ok)
	require.Equal(t, "gpt-5.6-sol", mapping["gpt-5.3-codex"])
	require.Equal(t, "gpt-5.6-sol", mapping["gpt-5.1-codex-mini"])
	require.Equal(t, "gpt-5.6-sol", mapping["gpt-5.4"])
}

func TestBulkUpdateAccounts_BindingOpenAIOAuthToGPTPlusAddsSafeMappingOnlyForOpenAI(t *testing.T) {
	accountRepo := &openAIGPTPlusAccountRepoStub{
		accountsByIDForGet: map[int64]*Account{
			1: {
				ID:       1,
				Platform: PlatformOpenAI,
				Type:     AccountTypeOAuth,
				Credentials: map[string]any{
					"access_token": "at",
					"model_mapping": map[string]any{
						"gpt-5.4": "gpt-5.4",
					},
				},
			},
			2: {
				ID:       2,
				Platform: PlatformAnthropic,
				Type:     AccountTypeOAuth,
				Credentials: map[string]any{
					"model_mapping": map[string]any{"claude-*": "claude-target"},
				},
			},
		},
	}
	groupRepo := &openAIGPTPlusGroupRepoStub{
		groups: map[int64]*Group{
			5: {ID: 5, Name: "GPT Plus", Platform: PlatformOpenAI, Status: StatusActive},
		},
	}
	svc := &adminServiceImpl{accountRepo: accountRepo, groupRepo: groupRepo}
	groupIDs := []int64{5}

	result, err := svc.BulkUpdateAccounts(context.Background(), &BulkUpdateAccountsInput{
		AccountIDs:            []int64{1, 2},
		GroupIDs:              &groupIDs,
		SkipMixedChannelCheck: true,
	})

	require.NoError(t, err)
	require.Equal(t, 2, result.Success)
	require.Equal(t, []int64{1, 2}, accountRepo.bindGroupCalls)
	require.Len(t, accountRepo.bulkUpdates, 1)
	require.Equal(t, []int64{1}, accountRepo.bulkUpdateIDs[0])
	mapping, ok := accountRepo.bulkUpdates[0].Credentials["model_mapping"].(map[string]any)
	require.True(t, ok)
	require.Equal(t, "gpt-5.6-sol", mapping["gpt-5.4"])
	require.Equal(t, "gpt-5.6-sol", mapping["gpt-5.2"])
	require.Equal(t, "gpt-image-1", mapping["gpt-image-1"])
}
