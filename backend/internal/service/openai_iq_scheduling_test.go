package service

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func makeTestOpenAIOAuthAccount(id int64, priority int, planType string, iqStatus string) *Account {
	creds := map[string]any{}
	if planType != "" {
		creds["plan_type"] = planType
	}
	extra := map[string]any{}
	if iqStatus != "" {
		extra[AccountExtraHookAIIQCheckKey] = map[string]any{
			"status": iqStatus,
		}
	}
	return &Account{
		ID:          id,
		Platform:    PlatformOpenAI,
		Type:        AccountTypeOAuth,
		Priority:    priority,
		Credentials: creds,
		Extra:       extra,
	}
}

func TestOpenAIIQScheduleOrderPaidIQFirst(t *testing.T) {
	// Expected strict Paid-IQ-First ladder:
	// Tier 0 (paid normal): Business(1) < Plus(20) < Pro(100)
	// Tier 1 (paid unchecked): Team(1) < Plus(20)
	// Tier 2 (paid error): Business(1) < Plus(20)  -- error prio=1 NEVER beats normal prio=20!
	// Tier 3 (paid degraded): Team(1) < Plus(20)
	// Tier 4 (Free bottom, NO IQ boost): Free(1, normal) < Free(200, unchecked) < Free(200, degraded)
	orderedExpected := []*Account{
		makeTestOpenAIOAuthAccount(1, 1, "self_serve_business_prolite", "normal"),
		makeTestOpenAIOAuthAccount(2, 20, "plus", "normal"),
		makeTestOpenAIOAuthAccount(3, 100, "pro", "normal"),
		makeTestOpenAIOAuthAccount(4, 1, "team", ""),
		makeTestOpenAIOAuthAccount(5, 20, "plus", ""),
		makeTestOpenAIOAuthAccount(6, 1, "self_serve_business_prolite", "error"),
		makeTestOpenAIOAuthAccount(7, 20, "plus", "error"),
		makeTestOpenAIOAuthAccount(8, 1, "team", "degraded"),
		makeTestOpenAIOAuthAccount(9, 20, "plus", "degraded"),
		makeTestOpenAIOAuthAccount(10, 1, "free", "normal"),
		makeTestOpenAIOAuthAccount(11, 200, "free", ""),
		makeTestOpenAIOAuthAccount(12, 200, "free", "degraded"),
	}

	input := make([]*Account, len(orderedExpected))
	for i := range orderedExpected {
		input[i] = orderedExpected[len(orderedExpected)-1-i]
	}
	sortOpenAIAccountsByPriorityIQAndLastUsed(input)

	gotIDs := make([]int64, len(input))
	wantIDs := make([]int64, len(orderedExpected))
	for i := range orderedExpected {
		gotIDs[i] = input[i].ID
		wantIDs[i] = orderedExpected[i].ID
	}
	require.Equal(t, wantIDs, gotIDs)

	for i := 0; i < len(orderedExpected)-1; i++ {
		leftP := openAIEffectiveSchedulingPriority(orderedExpected[i])
		rightP := openAIEffectiveSchedulingPriority(orderedExpected[i+1])
		require.Less(t, leftP, rightP, "account #%d should have lower effective priority than #%d", orderedExpected[i].ID, orderedExpected[i+1].ID)
	}
}

func TestOpenAIFreeNormalHasNoIQBoost(t *testing.T) {
	freeNormal := makeTestOpenAIOAuthAccount(101, 200, "free", "normal")
	freeUnchecked := makeTestOpenAIOAuthAccount(102, 200, "free", "")
	freeError := makeTestOpenAIOAuthAccount(103, 200, "free", "error")
	freeDegraded := makeTestOpenAIOAuthAccount(104, 200, "free", "degraded")

	require.Equal(t, 0, compareOpenAIIQScheduleOrder(freeNormal, freeUnchecked))
	require.Equal(t, 0, compareOpenAIIQScheduleOrder(freeNormal, freeError))
	require.Equal(t, openAIEffectiveSchedulingPriority(freeNormal), openAIEffectiveSchedulingPriority(freeUnchecked))
	require.Equal(t, -1, compareOpenAIIQScheduleOrder(freeUnchecked, freeDegraded))

	freeLegacyP1 := &Account{
		ID:          105,
		Platform:    PlatformOpenAI,
		Type:        AccountTypeOAuth,
		Priority:    1,
		Credentials: map[string]any{"chatgpt_plan_type": "Free"},
		Extra:       map[string]any{AccountExtraHookAIIQCheckKey: map[string]any{"status": "normal"}},
	}
	plusDegraded := makeTestOpenAIOAuthAccount(106, 20, "plus", "degraded")
	require.Equal(t, -1, compareOpenAIIQScheduleOrder(plusDegraded, freeLegacyP1))
}

func TestShuffleWithinOpenAISortGroupsRespectsIQAndFreeBoundaries(t *testing.T) {
	now := time.Now().Truncate(time.Second)
	mk := func(id int64, prio int, plan, iq string) accountWithLoad {
		acc := makeTestOpenAIOAuthAccount(id, prio, plan, iq)
		acc.LastUsedAt = &now
		return accountWithLoad{
			account:  acc,
			loadInfo: &AccountLoadInfo{AccountID: id, LoadRate: 0},
		}
	}

	base := []accountWithLoad{
		mk(1, 20, "plus", "normal"),
		mk(2, 20, "plus", "normal"),
		mk(3, 1, "team", ""),
		mk(4, 1, "self_serve_business_prolite", "error"),
		mk(5, 1, "free", "normal"),
	}
	for iter := 0; iter < 100; iter++ {
		cpy := append([]accountWithLoad(nil), base...)
		shuffleWithinOpenAISortGroups(cpy)
		require.ElementsMatch(t, []int64{1, 2}, []int64{cpy[0].account.ID, cpy[1].account.ID})
		require.Equal(t, int64(3), cpy[2].account.ID)
		require.Equal(t, int64(4), cpy[3].account.ID)
		require.Equal(t, int64(5), cpy[4].account.ID)
	}
}

func TestOpenAIGatewayIsBetterAccountRespectsPaidIQFirst(t *testing.T) {
	svc := &OpenAIGatewayService{}
	older := time.Now().Add(-time.Hour)
	newer := time.Now()

	plusNormalNewer := makeTestOpenAIOAuthAccount(1, 20, "plus", "normal")
	plusNormalNewer.LastUsedAt = &newer
	bizErrorOlder := makeTestOpenAIOAuthAccount(2, 1, "self_serve_business_prolite", "error")
	bizErrorOlder.LastUsedAt = &older
	freeNormalP1 := makeTestOpenAIOAuthAccount(3, 1, "free", "normal")

	// Verified normal Plus(20) MUST beat unverified/error Business(1)!
	require.True(t, svc.isBetterAccount(plusNormalNewer, bizErrorOlder))
	require.False(t, svc.isBetterAccount(bizErrorOlder, plusNormalNewer))

	// Paid Business(1) error still beats Free(1) normal.
	require.True(t, svc.isBetterAccount(bizErrorOlder, freeNormalP1))
	require.False(t, svc.isBetterAccount(freeNormalP1, bizErrorOlder))
}

func TestOpenAIAPIKeyAccountsUnaffectedByFreeDemotion(t *testing.T) {
	apiKeyAcc := &Account{
		ID:          201,
		Platform:    PlatformOpenAI,
		Type:        AccountTypeAPIKey,
		Priority:    1,
		Credentials: map[string]any{"plan_type": "free"},
	}
	require.False(t, isOpenAIOAuthFreeAccount(apiKeyAcc))
	require.Equal(t, 1, openAIIQScheduleKeyForAccount(apiKeyAcc).poolTier)
}

func makeEligibleTestOpenAIOAuthAccount(id int64, priority int, planType string, iqStatus string) Account {
	acc := makeTestOpenAIOAuthAccount(id, priority, planType, iqStatus)
	acc.Status = StatusActive
	acc.Schedulable = true
	acc.Concurrency = 10
	acc.Credentials["access_token"] = "tok"
	acc.GroupIDs = []int64{8}
	return *acc
}

func TestOpenAIIQStickyYieldTargetMaxTier(t *testing.T) {
	plusNormal := makeTestOpenAIOAuthAccount(1, 20, "plus", "normal")
	plusUnchecked := makeTestOpenAIOAuthAccount(2, 20, "plus", "")
	bizError := makeTestOpenAIOAuthAccount(3, 1, "self_serve_business_prolite", "error")
	bizDegraded := makeTestOpenAIOAuthAccount(4, 1, "self_serve_business_prolite", "degraded")
	freeNormal := makeTestOpenAIOAuthAccount(5, 200, "free", "normal")
	apiKeyDegraded := &Account{
		ID:       6,
		Platform: PlatformOpenAI,
		Type:     AccountTypeAPIKey,
		Priority: 1,
		Extra:    map[string]any{AccountExtraHookAIIQCheckKey: map[string]any{"status": "degraded"}},
	}

	_, ok := openAIIQStickyYieldTargetMaxTier(plusNormal)
	require.False(t, ok, "normal paid sticky must never yield for IQ")

	_, ok = openAIIQStickyYieldTargetMaxTier(plusUnchecked)
	require.False(t, ok, "unchecked paid sticky must never yield for IQ")

	maxTier, ok := openAIIQStickyYieldTargetMaxTier(bizError)
	require.True(t, ok)
	require.Equal(t, 0, maxTier, "probe-error paid sticky should yield only to verified normal paid")

	maxTier, ok = openAIIQStickyYieldTargetMaxTier(bizDegraded)
	require.True(t, ok)
	require.Equal(t, 1, maxTier, "degraded paid sticky should yield to normal or unchecked paid")

	maxTier, ok = openAIIQStickyYieldTargetMaxTier(freeNormal)
	require.True(t, ok)
	require.Equal(t, 1, maxTier, "free sticky should yield to normal or unchecked paid")

	_, ok = openAIIQStickyYieldTargetMaxTier(apiKeyDegraded)
	require.False(t, ok, "non-OAuth API key sticky must be unaffected")
}

func TestOpenAIIQShouldYieldStickyTo(t *testing.T) {
	svc := &OpenAIGatewayService{}
	ctx := context.Background()
	groupID := int64(8)

	bizDegraded := makeEligibleTestOpenAIOAuthAccount(83990, 1, "self_serve_business_prolite", "degraded")
	otherDegraded := makeEligibleTestOpenAIOAuthAccount(83835, 1, "self_serve_business_prolite", "degraded")
	freeNormal := makeEligibleTestOpenAIOAuthAccount(80001, 200, "free", "normal")
	plusNormal := makeEligibleTestOpenAIOAuthAccount(84040, 20, "plus", "normal")
	plusUnchecked := makeEligibleTestOpenAIOAuthAccount(84052, 20, "plus", "")
	bizError := makeEligibleTestOpenAIOAuthAccount(84044, 1, "self_serve_business_prolite", "error")
	teamNormal := makeEligibleTestOpenAIOAuthAccount(83900, 1, "team", "normal")

	futureReset := time.Now().Add(time.Hour)
	plusNormalRateLimited := makeEligibleTestOpenAIOAuthAccount(84041, 20, "plus", "normal")
	plusNormalRateLimited.RateLimitResetAt = &futureReset

	// 1. Degraded sticky yields when an eligible normal Plus account is online
	require.True(t, svc.openAIIQShouldYieldStickyTo(
		ctx, &bizDegraded, []Account{bizDegraded, plusNormal}, &groupID, PlatformOpenAI, "gpt-6.3-astra", false, nil, OpenAIEndpointCapabilityResponses,
	))

	// 2. Degraded sticky yields when an eligible unchecked Plus account is online
	require.True(t, svc.openAIIQShouldYieldStickyTo(
		ctx, &bizDegraded, []Account{bizDegraded, plusUnchecked}, &groupID, PlatformOpenAI, "gpt-6.3-astra", false, nil, OpenAIEndpointCapabilityResponses,
	))

	// 3. Degraded sticky does NOT yield when normal Plus is rate-limited / excluded / only degraded or Free remain
	require.False(t, svc.openAIIQShouldYieldStickyTo(
		ctx, &bizDegraded, []Account{bizDegraded, otherDegraded, freeNormal, plusNormalRateLimited}, &groupID, PlatformOpenAI, "gpt-6.3-astra", false, nil, OpenAIEndpointCapabilityResponses,
	))
	require.False(t, svc.openAIIQShouldYieldStickyTo(
		ctx, &bizDegraded, []Account{bizDegraded, plusNormal}, &groupID, PlatformOpenAI, "gpt-6.3-astra", false, map[int64]struct{}{plusNormal.ID: {}}, OpenAIEndpointCapabilityResponses,
	))

	// 4. Probe-error sticky yields to verified normal paid, NOT to unchecked or degraded paid
	require.True(t, svc.openAIIQShouldYieldStickyTo(
		ctx, &bizError, []Account{bizError, plusNormal}, &groupID, PlatformOpenAI, "gpt-6.3-astra", false, nil, OpenAIEndpointCapabilityResponses,
	))
	require.False(t, svc.openAIIQShouldYieldStickyTo(
		ctx, &bizError, []Account{bizError, plusUnchecked, otherDegraded}, &groupID, PlatformOpenAI, "gpt-6.3-astra", false, nil, OpenAIEndpointCapabilityResponses,
	))

	// 5. Free sticky yields when paid normal or unchecked is online, NOT when only degraded paid or Free remain
	require.True(t, svc.openAIIQShouldYieldStickyTo(
		ctx, &freeNormal, []Account{freeNormal, plusNormal}, &groupID, PlatformOpenAI, "gpt-6.3-astra", false, nil, OpenAIEndpointCapabilityResponses,
	))
	require.False(t, svc.openAIIQShouldYieldStickyTo(
		ctx, &freeNormal, []Account{freeNormal, bizDegraded}, &groupID, PlatformOpenAI, "gpt-6.3-astra", false, nil, OpenAIEndpointCapabilityResponses,
	))

	// 6. Verified normal Plus sticky NEVER yields (even when priority=1 normal Team exists)
	require.False(t, svc.openAIIQShouldYieldStickyTo(
		ctx, &plusNormal, []Account{plusNormal, teamNormal}, &groupID, PlatformOpenAI, "gpt-6.3-astra", false, nil, OpenAIEndpointCapabilityResponses,
	))
}


type openAIFallbackGroupRepoStub struct {
	GroupRepository
	groups map[int64]*Group
}

func (r *openAIFallbackGroupRepoStub) GetByIDLite(_ context.Context, id int64) (*Group, error) {
	if g, ok := r.groups[id]; ok {
		return g, nil
	}
	return nil, ErrGroupNotFound
}

func TestOpenAIIQFallbackGroupResolution(t *testing.T) {
	econID := int64(14)
	inactiveID := int64(15)
	claudeID := int64(16)
	loopID := int64(17)
	selfID := int64(18)

	repo := &openAIFallbackGroupRepoStub{
		groups: map[int64]*Group{
			8:  {ID: 8, Platform: PlatformOpenAI, Status: StatusActive, FallbackGroupID: &econID},
			14: {ID: 14, Platform: PlatformOpenAI, Status: StatusActive},
			15: {ID: 15, Platform: PlatformOpenAI, Status: StatusDisabled},
			16: {ID: 16, Platform: PlatformAnthropic, Status: StatusActive},
			17: {ID: 17, Platform: PlatformOpenAI, Status: StatusActive, FallbackGroupID: &loopID},
			18: {ID: 18, Platform: PlatformOpenAI, Status: StatusActive, FallbackGroupID: &selfID},
			19: {ID: 19, Platform: PlatformOpenAI, Status: StatusActive, FallbackGroupID: &inactiveID},
			20: {ID: 20, Platform: PlatformOpenAI, Status: StatusActive, FallbackGroupID: &claudeID},
		},
	}
	svc := &OpenAIGatewayService{
		schedulerSnapshot: &SchedulerSnapshotService{groupRepo: repo},
	}
	ctx := context.Background()

	// 1. Active OpenAI group #8 -> #14 resolves cleanly
	nextID, ok := svc.nextOpenAIFallbackGroupID(ctx, 8, map[int64]struct{}{8: {}})
	require.True(t, ok)
	require.Equal(t, int64(14), nextID)

	// 2. Group without FallbackGroupID stops cleanly
	_, ok = svc.nextOpenAIFallbackGroupID(ctx, 14, map[int64]struct{}{8: {}, 14: {}})
	require.False(t, ok)

	// 3. Visited cycle is blocked
	_, ok = svc.nextOpenAIFallbackGroupID(ctx, 8, map[int64]struct{}{8: {}, 14: {}})
	require.False(t, ok)

	// 4. Self-loop is blocked
	_, ok = svc.nextOpenAIFallbackGroupID(ctx, 18, map[int64]struct{}{18: {}})
	require.False(t, ok)

	// 5. Inactive fallback target is rejected
	_, ok = svc.nextOpenAIFallbackGroupID(ctx, 19, map[int64]struct{}{19: {}})
	require.False(t, ok)

	// 6. Cross-platform (non-OpenAI) fallback target is rejected
	_, ok = svc.nextOpenAIFallbackGroupID(ctx, 20, map[int64]struct{}{20: {}})
	require.False(t, ok)

	// 7. Primary-only group restriction blocks cross-group fallback
	restrictedCtx := WithAPIKeyGroupConstraint(ctx, &APIKey{primaryOnlyGroupID: 8})
	_, ok = svc.nextOpenAIFallbackGroupID(restrictedCtx, 8, map[int64]struct{}{8: {}})
	require.False(t, ok)
}

func TestOpenAIIQCompactRetrySortOrder(t *testing.T) {
	bizDegraded := makeEligibleTestOpenAIOAuthAccount(83990, 1, "self_serve_business_prolite", "degraded")
	plusNormal := makeEligibleTestOpenAIOAuthAccount(84040, 20, "plus", "normal")
	freeNormal := makeEligibleTestOpenAIOAuthAccount(80001, 1, "free", "normal")

	ordered := sortOpenAICompactRetryCandidates([]openAIAccountCandidateScore{
		{account: &freeNormal},
		{account: &bizDegraded},
		{account: &plusNormal},
	})
	require.Len(t, ordered, 3)
	require.Equal(t, plusNormal.ID, ordered[0].account.ID, "verified normal Plus must rank ahead of degraded Business")
	require.Equal(t, bizDegraded.ID, ordered[1].account.ID, "degraded Business must rank ahead of Free")
	require.Equal(t, freeNormal.ID, ordered[2].account.ID, "Free must stay at bottom")
}


type openAIFallbackSchedulerCacheStub struct {
	SchedulerCache
	byGroup  map[int64][]*Account
	accounts map[int64]*Account
}

func (c *openAIFallbackSchedulerCacheStub) GetSnapshot(_ context.Context, bucket SchedulerBucket) ([]*Account, bool, error) {
	accs := c.byGroup[bucket.GroupID]
	out := make([]*Account, len(accs))
	for i, a := range accs {
		cp := *a
		out[i] = &cp
	}
	return out, true, nil
}

func (c *openAIFallbackSchedulerCacheStub) GetAccount(_ context.Context, accountID int64) (*Account, error) {
	if a, ok := c.accounts[accountID]; ok {
		cp := *a
		return &cp, nil
	}
	return nil, nil
}

type openAIFallbackAccountRepoStub struct {
	AccountRepository
	accounts map[int64]*Account
}

func (r *openAIFallbackAccountRepoStub) GetByID(_ context.Context, id int64) (*Account, error) {
	if a, ok := r.accounts[id]; ok {
		cp := *a
		return &cp, nil
	}
	return nil, ErrAccountNotFound
}

func TestOpenAIIQEmptyPoolFallbackSelection(t *testing.T) {
	fullGroupID := int64(8)
	econGroupID := int64(14)
	futureReset := time.Now().Add(15 * time.Minute)

	fullAcc := makeEligibleTestOpenAIOAuthAccount(84210, 20, "plus", "normal")
	fullAcc.GroupIDs = []int64{fullGroupID}
	fullAcc.RateLimitResetAt = &futureReset

	econAcc := makeEligibleTestOpenAIOAuthAccount(83990, 1, "self_serve_business_prolite", "degraded")
	econAcc.GroupIDs = []int64{econGroupID}

	groupRepo := &openAIFallbackGroupRepoStub{
		groups: map[int64]*Group{
			fullGroupID: {ID: fullGroupID, Platform: PlatformOpenAI, Status: StatusActive, FallbackGroupID: &econGroupID},
			econGroupID: {ID: econGroupID, Platform: PlatformOpenAI, Status: StatusActive},
		},
	}
	cacheStub := &openAIFallbackSchedulerCacheStub{
		byGroup: map[int64][]*Account{
			fullGroupID: {&fullAcc},
			econGroupID: {&econAcc},
		},
		accounts: map[int64]*Account{
			fullAcc.ID: &fullAcc,
			econAcc.ID: &econAcc,
		},
	}
	accRepo := &openAIFallbackAccountRepoStub{
		accounts: cacheStub.accounts,
	}
	svc := &OpenAIGatewayService{
		accountRepo:        accRepo,
		schedulerSnapshot:  NewSchedulerSnapshotService(cacheStub, nil, accRepo, groupRepo, nil),
		cache:              &stubGatewayCache{},
		concurrencyService: NewConcurrencyService(stubConcurrencyCache{}),
	}
	ctx := context.Background()

	// 1. Primary pool #8 exhausted -> SelectAccountWithSchedulerForCapability falls back to #14
	sel, _, err := svc.SelectAccountWithSchedulerForCapability(
		ctx, &fullGroupID, "", "", "gpt-6.3-astra", nil,
		OpenAIUpstreamTransportAny, OpenAIEndpointCapabilityResponses, false, false, true,
	)
	require.NoError(t, err)
	require.NotNil(t, sel)
	require.Equal(t, econAcc.ID, sel.Account.ID, "exhausted #8 must fall back to #14")
	if sel.ReleaseFunc != nil {
		sel.ReleaseFunc()
	}

	// 2. Primary pool #8 exhausted -> SelectAccountWithLoadAwareness also falls back to #14
	sel2, err := svc.SelectAccountWithLoadAwareness(ctx, &fullGroupID, "", "gpt-6.3-astra", nil)
	require.NoError(t, err)
	require.NotNil(t, sel2)
	require.Equal(t, econAcc.ID, sel2.Account.ID, "legacy load-awareness path must also fall back to #14")
	if sel2.ReleaseFunc != nil {
		sel2.ReleaseFunc()
	}

	// 3. Once #8 recovers, #8 full-IQ account wins immediately (never touches #14)
	fullAcc.RateLimitResetAt = nil
	sel3, _, err := svc.SelectAccountWithSchedulerForCapability(
		ctx, &fullGroupID, "", "", "gpt-6.3-astra", nil,
		OpenAIUpstreamTransportAny, OpenAIEndpointCapabilityResponses, false, false, true,
	)
	require.NoError(t, err)
	require.NotNil(t, sel3)
	require.Equal(t, fullAcc.ID, sel3.Account.ID, "recovered #8 must immediately serve full-IQ account")
	if sel3.ReleaseFunc != nil {
		sel3.ReleaseFunc()
	}
}


func TestOpenAIIQTurnAdmissionAllowsFallbackGroup(t *testing.T) {
	fullGroupID := int64(8)
	econGroupID := int64(14)
	otherGroupID := int64(13)

	groupRepo := &openAIFallbackGroupRepoStub{
		groups: map[int64]*Group{
			fullGroupID:  {ID: fullGroupID, Platform: PlatformOpenAI, Status: StatusActive, FallbackGroupID: &econGroupID},
			econGroupID:  {ID: econGroupID, Platform: PlatformOpenAI, Status: StatusActive},
			otherGroupID: {ID: otherGroupID, Platform: PlatformOpenAI, Status: StatusActive},
		},
	}
	svc := &OpenAIGatewayService{
		schedulerSnapshot: &SchedulerSnapshotService{groupRepo: groupRepo},
	}
	ctx := context.Background()

	econAcc := makeEligibleTestOpenAIOAuthAccount(83990, 1, "self_serve_business_prolite", "degraded")
	econAcc.GroupIDs = []int64{econGroupID}

	otherAcc := makeEligibleTestOpenAIOAuthAccount(83837, 1, "plus", "normal")
	otherAcc.GroupIDs = []int64{otherGroupID}

	// 1. Account in configured fallback group #14 is admitted for primary group #8
	latest, err := svc.latestOpenAITurnAccountForGroup(ctx, &econAcc, fullGroupID, true)
	require.NoError(t, err)
	require.NotNil(t, latest)
	require.Equal(t, econAcc.ID, latest.ID)

	// 2. Account in unrelated group #13 is STILL rejected with group_membership_changed
	_, err = svc.latestOpenAITurnAccountForGroup(ctx, &otherAcc, fullGroupID, true)
	require.Error(t, err)
	var denied *OpenAITurnAdmissionError
	require.ErrorAs(t, err, &denied)
	require.Equal(t, "group_membership_changed", denied.Reason)

	// 3. Primary-only group restriction STILL rejects fallback group #14
	restrictedCtx := WithAPIKeyGroupConstraint(ctx, &APIKey{primaryOnlyGroupID: fullGroupID})
	_, err = svc.latestOpenAITurnAccountForGroup(restrictedCtx, &econAcc, fullGroupID, true)
	require.Error(t, err)
	require.ErrorAs(t, err, &denied)
	require.Equal(t, "group_membership_changed", denied.Reason)
}


func TestOpenAIIQOverloaded503AllowsCrossAccountFailover(t *testing.T) {
	svc := &OpenAIGatewayService{}
	acc := makeEligibleTestOpenAIOAuthAccount(84174, 20, "plus", "degraded")

	body := []byte(`{"error":{"message":"Our servers are currently overloaded. Please try again later.","type":"server_error"}}`)
	for _, status := range []int{502, 503, 504} {
		fo := svc.newOpenAIHTTPAccountFailoverError(&acc, status, nil, body, "Our servers are currently overloaded", false, false)
		require.NotNil(t, fo)
		require.True(t, fo.RetryableOnSameAccount, "status %d should retry same account first", status)
		require.Equal(t, 1, fo.SameAccountRetryMax, "status %d should cap same-account retry to 1 before switching", status)
		require.False(t, fo.SameAccountRetryOnly(), "status %d must allow cross-account failover after same-account retry exhausts", status)
		require.Equal(t, GatewayFailureScopeProvider, fo.Scope)
	}
}


func TestOpenAIOAuthFreePlanGatedModelFiltering(t *testing.T) {
	ctx := context.Background()
	freeAcc := makeEligibleTestOpenAIOAuthAccount(83594, 200, "free", "")
	plusAcc := makeEligibleTestOpenAIOAuthAccount(84200, 20, "plus", "normal")
	apiKeyAcc := &Account{
		ID:          83837,
		Platform:    PlatformOpenAI,
		Type:        AccountTypeAPIKey,
		Status:      StatusActive,
		Schedulable: true,
		Credentials: map[string]any{"plan_type": "free", "api_key": "k"},
	}

	for _, gated := range []string{
		"gpt-6.3-astra", "gpt-6.2-astra", "gpt-6.2-sol", "gpt-6.1-sol",
		"gpt-6-astra", "gpt-5.4", "gpt-5.4-mini", "6.2 Astra",
	} {
		require.True(t, isOpenAIOAuthFreePlanGatedModel(ctx, &freeAcc, gated), "free should skip %s", gated)
		require.False(t, openAISchedulingModelSupported(ctx, &freeAcc, gated, false), "scheduler gate should reject free for %s", gated)
		require.False(t, isOpenAIOAuthFreePlanGatedModel(ctx, &plusAcc, gated), "paid should allow %s", gated)
		require.True(t, openAISchedulingModelSupported(ctx, &plusAcc, gated, false), "scheduler gate should allow paid for %s", gated)
		require.False(t, isOpenAIOAuthFreePlanGatedModel(ctx, apiKeyAcc, gated), "apikey should never be filtered for %s", gated)
	}

	for _, allowed := range []string{"", "codex-auto-review", "gpt-image-2.6-sunburst", "gpt-image-2"} {
		require.False(t, isOpenAIOAuthFreePlanGatedModel(ctx, &freeAcc, allowed), "free should allow %s", allowed)
	}

	imgCtx := WithOpenAIImagesEndpoint(WithOpenAIImageGenerationIntent(ctx))
	require.False(t, isOpenAIOAuthFreePlanGatedModel(imgCtx, &freeAcc, "gpt-image-2.6-sunburst"))
}

func TestOpenAIModelsAndTokenCountSelectionFollowsFallbackGroupID(t *testing.T) {
	fbID := int64(14)
	groupRepo := &openAIFallbackGroupRepoStub{
		groups: map[int64]*Group{
			8:  {ID: 8, Platform: PlatformOpenAI, Status: StatusActive, FallbackGroupID: &fbID},
			14: {ID: 14, Platform: PlatformOpenAI, Status: StatusActive},
		},
	}
	fbPaid := makeEligibleTestOpenAIOAuthAccount(84145, 1, "self_serve_business_prolite", "degraded")
	fbPaid.GroupIDs = []int64{14}
	fbFree := makeEligibleTestOpenAIOAuthAccount(83594, 200, "free", "")
	fbFree.GroupIDs = []int64{14}

	cacheStub := &openAIFallbackSchedulerCacheStub{
		byGroup: map[int64][]*Account{
			8:  {},
			14: {&fbFree, &fbPaid},
		},
		accounts: map[int64]*Account{
			fbPaid.ID: &fbPaid,
			fbFree.ID: &fbFree,
		},
	}
	accRepo := &openAIFallbackAccountRepoStub{accounts: cacheStub.accounts}
	svc := &OpenAIGatewayService{
		accountRepo:       accRepo,
		schedulerSnapshot: NewSchedulerSnapshotService(cacheStub, nil, accRepo, groupRepo, nil),
		cache:             &stubGatewayCache{},
	}
	ctx := context.Background()
	primaryID := int64(8)

	// /v1/models path (requestedModel==""): empty #8 falls back to #14 and picks Paid over Free
	got, err := svc.SelectAccountForModelWithExclusions(ctx, &primaryID, "", "", nil)
	require.NoError(t, err)
	require.NotNil(t, got)
	require.Equal(t, int64(84145), got.ID)

	// count_tokens path (requestedModel=="gpt-6.3-astra"): empty #8 falls back to #14, skips Free, picks Paid
	gotTC, err := svc.SelectAccountForTokenCount(ctx, &primaryID, "", "gpt-6.3-astra", "", PlatformOpenAI)
	require.NoError(t, err)
	require.NotNil(t, gotTC)
	require.Equal(t, int64(84145), gotTC.ID)

	// When only Free remains in #14 for gpt-6.3-astra, returns ErrNoAvailableAccounts instead of picking doomed Free
	cacheStub.byGroup[14] = []*Account{&fbFree}
	_, err = svc.SelectAccountForTokenCount(ctx, &primaryID, "", "gpt-6.3-astra", "", PlatformOpenAI)
	require.ErrorIs(t, err, ErrNoAvailableAccounts)

	// Primary-only key restriction still blocks cross-group fallback
	cacheStub.byGroup[14] = []*Account{&fbPaid}
	restrictedCtx := WithAPIKeyGroupConstraint(ctx, &APIKey{primaryOnlyGroupID: 8})
	_, err = svc.SelectAccountForModelWithExclusions(restrictedCtx, &primaryID, "", "", nil)
	require.ErrorIs(t, err, ErrNoAvailableAccounts)
}
