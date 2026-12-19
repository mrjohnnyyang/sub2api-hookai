package service

import (
	"context"
	mathrand "math/rand"
	"slices"
	"sort"
	"strings"
)

// AccountExtraHookAIIQCheckKey is the Account.Extra key written by
// /usr/local/sbin/sub2api-iq-patrol.py (and preserved in the scheduler Redis
// metadata projection by filterSchedulerExtra).
const AccountExtraHookAIIQCheckKey = "hookai_iq_check"

const (
	openAIIQStatusNormal   = "normal"
	openAIIQStatusDegraded = "degraded"
	openAIIQStatusError    = "error"
)

// openAIIQScheduleKey captures HookAI's paid-IQ-first scheduling order for
// OpenAI accounts without mutating Account.Priority in PostgreSQL:
//   - poolTier 0: non-Free accounts verified normal (不降智 via codex-candy-v3),
//     ordered by Account.Priority ASC (Team/Business 1 < Plus 20 < Pro 100).
//     Ensures unverified or error priority=1 accounts NEVER cut ahead of
//     verified full-IQ Plus/Pro accounts.
//   - poolTier 1: non-Free unchecked accounts (未测智), ordered by Priority ASC.
//   - poolTier 2: non-Free probe-error accounts (测智异常), ordered by Priority ASC.
//   - poolTier 3: non-Free confirmed degraded accounts (疑似降智), Priority ASC.
//   - poolTier 4: OpenAI OAuth Free accounts (plan_type=free), ALWAYS placed at
//     the absolute bottom of the pool and NEVER boosted by "normal" IQ marks.
//     Within Free, non-degraded (iqRank 0) precedes degraded (iqRank 1).
type openAIIQScheduleKey struct {
	poolTier int
	priority int
	iqRank   int
}

func isOpenAIOAuthFreeAccount(account *Account) bool {
	if account == nil || account.Platform != PlatformOpenAI || account.Type != AccountTypeOAuth {
		return false
	}
	plan := ""
	if account.Credentials != nil {
		if v, ok := account.Credentials["plan_type"].(string); ok && strings.TrimSpace(v) != "" {
			plan = v
		} else if v, ok := account.Credentials["chatgpt_plan_type"].(string); ok && strings.TrimSpace(v) != "" {
			plan = v
		}
	}
	if strings.TrimSpace(plan) == "" && account.Extra != nil {
		if v, ok := account.Extra["plan_type"].(string); ok && strings.TrimSpace(v) != "" {
			plan = v
		} else if v, ok := account.Extra["chatgpt_plan_type"].(string); ok && strings.TrimSpace(v) != "" {
			plan = v
		}
	}
	return strings.EqualFold(strings.TrimSpace(plan), "free")
}

// isOpenAIOAuthFreePlanGatedModel reports whether requestedModel is a paid-only
// OpenAI Codex model (gpt-5.*, gpt-6.*, etc.) that ChatGPT Free OAuth accounts
// deterministically reject with HTTP 400 (upstream_400_codex_plan_gated_model).
// Filtering Free OAuth accounts before dispatch prevents mixed fallback pools
// (such as #14) from burning max_account_switches on guaranteed-400 Free hits.
func isOpenAIOAuthFreePlanGatedModel(ctx context.Context, account *Account, requestedModel string) bool {
	if !isOpenAIOAuthFreeAccount(account) {
		return false
	}
	if strings.TrimSpace(requestedModel) == "" {
		return false
	}
	if openAIImageRequestModel(ctx, requestedModel) != "" || isOpenAIImageModel(requestedModel) {
		return false
	}
	candidates := []string{strings.ToLower(strings.TrimSpace(requestedModel))}
	if mapped := strings.ToLower(strings.TrimSpace(account.GetMappedModel(requestedModel))); mapped != "" && mapped != candidates[0] {
		candidates = append(candidates, mapped)
	}
	for _, m := range candidates {
		if m == "" || m == "codex-auto-review" || isOpenAIImageModel(m) || strings.HasPrefix(m, "gpt-image") {
			continue
		}
		if strings.HasPrefix(m, "gpt-6") || strings.HasPrefix(m, "gpt-5") ||
			strings.HasPrefix(m, "6.") || strings.HasPrefix(m, "5.") {
			return true
		}
	}
	return false
}

func openAIIQStatus(account *Account) string {
	if account == nil || account.Extra == nil {
		return ""
	}
	raw, ok := account.Extra[AccountExtraHookAIIQCheckKey]
	if !ok || raw == nil {
		return ""
	}
	obj, ok := raw.(map[string]any)
	if !ok || obj == nil {
		return ""
	}
	status, _ := obj["status"].(string)
	switch strings.ToLower(strings.TrimSpace(status)) {
	case openAIIQStatusNormal:
		return openAIIQStatusNormal
	case openAIIQStatusDegraded:
		return openAIIQStatusDegraded
	case openAIIQStatusError:
		return openAIIQStatusError
	default:
		return ""
	}
}

func openAIIQScheduleKeyForAccount(account *Account) openAIIQScheduleKey {
	if account == nil {
		return openAIIQScheduleKey{poolTier: 4, priority: 1 << 30, iqRank: 2}
	}
	status := openAIIQStatus(account)
	if isOpenAIOAuthFreeAccount(account) {
		iqRank := 0
		if status == openAIIQStatusDegraded {
			iqRank = 1
		}
		return openAIIQScheduleKey{
			poolTier: 4,
			priority: account.Priority,
			iqRank:   iqRank,
		}
	}
	// Paid / non-Free accounts: verified normal (0) < unchecked (1) < error (2) < degraded (3).
	// Within each tier, preserve Account.Priority ASC strictly.
	poolTier := 1 // unchecked
	switch status {
	case openAIIQStatusNormal:
		poolTier = 0
	case openAIIQStatusError:
		poolTier = 2
	case openAIIQStatusDegraded:
		poolTier = 3
	}
	return openAIIQScheduleKey{
		poolTier: poolTier,
		priority: account.Priority,
		iqRank:   0,
	}
}

// compareOpenAIIQScheduleOrder returns -1 if a should be scheduled before b,
// +1 if b should be scheduled before a, and 0 if they sit in the same
// (poolTier, priority, iqRank) tier.
func compareOpenAIIQScheduleOrder(a, b *Account) int {
	ka := openAIIQScheduleKeyForAccount(a)
	kb := openAIIQScheduleKeyForAccount(b)
	if ka.poolTier != kb.poolTier {
		if ka.poolTier < kb.poolTier {
			return -1
		}
		return 1
	}
	if ka.priority != kb.priority {
		if ka.priority < kb.priority {
			return -1
		}
		return 1
	}
	if ka.iqRank != kb.iqRank {
		if ka.iqRank < kb.iqRank {
			return -1
		}
		return 1
	}
	return 0
}

// openAIEffectiveSchedulingPriority maps openAIIQScheduleKey to a monotonic
// scalar for the advanced weighted scheduler's priorityFactor normalization.
// When all candidates are unchecked non-Free accounts, the affine transform
// 100000 + priority*10 preserves exact upstream priorityFactor ratios.
func openAIEffectiveSchedulingPriority(account *Account) int {
	if account == nil {
		return 0
	}
	key := openAIIQScheduleKeyForAccount(account)
	return key.poolTier*100000 + key.priority*10 + key.iqRank*3
}

func sameOpenAIAccountWithLoadGroup(a, b accountWithLoad) bool {
	if compareOpenAIIQScheduleOrder(a.account, b.account) != 0 {
		return false
	}
	if a.loadInfo.LoadRate != b.loadInfo.LoadRate {
		return false
	}
	return sameLastUsedAt(a.account.LastUsedAt, b.account.LastUsedAt)
}

// shuffleWithinOpenAISortGroups shuffles accounts that share identical
// (poolTier, Priority, iqRank, LoadRate, LastUsedAt) so concurrent requests do
// not hotspot a single account while strictly preserving IQ and Free boundaries.
func shuffleWithinOpenAISortGroups(accounts []accountWithLoad) {
	if len(accounts) <= 1 {
		return
	}
	i := 0
	for i < len(accounts) {
		j := i + 1
		for j < len(accounts) && sameOpenAIAccountWithLoadGroup(accounts[i], accounts[j]) {
			j++
		}
		if j-i > 1 {
			mathrand.Shuffle(j-i, func(a, b int) {
				accounts[i+a], accounts[i+b] = accounts[i+b], accounts[i+a]
			})
		}
		i = j
	}
}

// sortOpenAIAccountsByPriorityIQAndLastUsed sorts OpenAI fallback/wait
// candidates by HookAI paid-IQ-first order then LRU LastUsedAt, shuffling only
// within identical (scheduleKey, LastUsedAt) groups.
func sortOpenAIAccountsByPriorityIQAndLastUsed(accounts []*Account) {
	sort.SliceStable(accounts, func(i, j int) bool {
		a, b := accounts[i], accounts[j]
		if cmp := compareOpenAIIQScheduleOrder(a, b); cmp != 0 {
			return cmp < 0
		}
		switch {
		case a.LastUsedAt == nil && b.LastUsedAt != nil:
			return true
		case a.LastUsedAt != nil && b.LastUsedAt == nil:
			return false
		case a.LastUsedAt == nil && b.LastUsedAt == nil:
			return false
		default:
			return a.LastUsedAt.Before(*b.LastUsedAt)
		}
	})
	if len(accounts) <= 1 {
		return
	}
	i := 0
	for i < len(accounts) {
		j := i + 1
		for j < len(accounts) &&
			compareOpenAIIQScheduleOrder(accounts[i], accounts[j]) == 0 &&
			sameLastUsedAt(accounts[i].LastUsedAt, accounts[j].LastUsedAt) {
			j++
		}
		if j-i > 1 {
			mathrand.Shuffle(j-i, func(a, b int) {
				accounts[i+a], accounts[i+b] = accounts[i+b], accounts[i+a]
			})
		}
		i = j
	}
}

// openAIIQStickyYieldTargetMaxTier returns the highest candidate poolTier
// allowed to break a sticky session currently pinned to sticky:
//   - Paid verified normal (tier 0) or paid unchecked (tier 1): never yield
//     for IQ, preserving prompt-cache locality on healthy sessions.
//   - Paid probe-error (tier 2): yield only when a verified normal paid
//     account (tier 0) is immediately eligible.
//   - Paid confirmed degraded (tier 3) or Free (tier 4): yield whenever a
//     verified normal (tier 0) or unchecked (tier 1) paid account is
//     immediately eligible.
// Non-OpenAI or API-Key accounts are untouched (returns false).
func openAIIQStickyYieldTargetMaxTier(sticky *Account) (int, bool) {
	if sticky == nil || !sticky.IsOpenAIOAuth() {
		return -1, false
	}
	key := openAIIQScheduleKeyForAccount(sticky)
	switch {
	case key.poolTier >= 3:
		return 1, true
	case key.poolTier == 2:
		return 0, true
	default:
		return -1, false
	}
}

// openAIIQShouldYieldStickyTo reports whether a sticky session pinned to a
// degraded, probe-error, or Free OAuth account should yield because at least
// one higher-tier paid account in accounts is immediately eligible and has
// available capacity.
func (s *OpenAIGatewayService) openAIIQShouldYieldStickyTo(
	ctx context.Context,
	sticky *Account,
	accounts []Account,
	groupID *int64,
	platform string,
	requestedModel string,
	requireCompact bool,
	excludedIDs map[int64]struct{},
	requiredCapability OpenAIEndpointCapability,
) bool {
	if s == nil || len(accounts) == 0 {
		return false
	}
	maxTier, shouldCheck := openAIIQStickyYieldTargetMaxTier(sticky)
	if !shouldCheck {
		return false
	}
	platform = NormalizeOpenAICompatiblePlatform(platform)
	if platform != PlatformOpenAI {
		return false
	}

	needsUpstreamCheck := s.needsUpstreamChannelRestrictionCheck(ctx, groupID)
	parentLookup := s.parentAccountLookup(ctx)

	var eligible []*Account
	for i := range accounts {
		acc := &accounts[i]
		if acc.ID == sticky.ID {
			continue
		}
		if excludedIDs != nil {
			if _, excluded := excludedIDs[acc.ID]; excluded {
				continue
			}
		}
		if openAIIQScheduleKeyForAccount(acc).poolTier > maxTier {
			continue
		}
		if !isOpenAICompatibleAccountEligibleForRequest(ctx, acc, groupID, platform, requestedModel, false, requiredCapability) {
			continue
		}
		if !parentHealthyForShadow(acc, parentLookup) {
			continue
		}
		if s.isExcelBPSModelCoolingDown(acc, requestedModel) || s.isExcelBPSCoolingDown(acc, requestedModel) {
			continue
		}
		if s.isOpenAIAccountRequestRuntimeBlocked(acc, requestedModel, requireCompact) {
			continue
		}
		if needsUpstreamCheck && s.isUpstreamModelRestrictedByChannel(ctx, *groupID, acc, requestedModel, requireCompact) {
			continue
		}
		if vetoed, _ := openAIProfitControlVetoReason(ctx, acc); vetoed {
			continue
		}
		if acc.IsOpenAIOAuth() {
			allowed, _, rpmErr := s.OpenAIRPMSchedulable(ctx, acc, true)
			if rpmErr != nil || !allowed {
				continue
			}
		}
		eligible = append(eligible, acc)
	}
	if len(eligible) == 0 {
		return false
	}

	var loadMap map[int64]*AccountLoadInfo
	if s.concurrencyService != nil {
		accountLoads := make([]AccountWithConcurrency, 0, len(eligible))
		for _, acc := range eligible {
			accountLoads = append(accountLoads, AccountWithConcurrency{
				ID:             acc.ID,
				MaxConcurrency: acc.Concurrency,
			})
		}
		if lm, err := s.concurrencyService.GetAccountsLoadBatch(ctx, accountLoads); err == nil {
			loadMap = lm
		}
	}

	sortOpenAIAccountsByPriorityIQAndLastUsed(eligible)

	for _, acc := range eligible {
		if loadMap != nil {
			if li := loadMap[acc.ID]; li != nil && li.LoadRate >= 100 {
				continue
			}
		}
		fresh := s.recheckSelectedOpenAIAccountFromDB(ctx, acc, groupID, platform, requestedModel, requireCompact, requiredCapability)
		if fresh == nil {
			continue
		}
		if !s.openAIAccountMatchesRequestGroup(ctx, fresh, groupID) {
			continue
		}
		if openAIIQScheduleKeyForAccount(fresh).poolTier > maxTier {
			continue
		}
		if s.isOpenAIAccountRequestRuntimeBlocked(fresh, requestedModel, requireCompact) {
			continue
		}
		return true
	}
	return false
}

func (s *OpenAIGatewayService) openAIIQShouldYieldSticky(
	ctx context.Context,
	sticky *Account,
	groupID *int64,
	platform string,
	requestedModel string,
	requireCompact bool,
	excludedIDs map[int64]struct{},
	requiredCapability OpenAIEndpointCapability,
) bool {
	if s == nil {
		return false
	}
	if _, shouldCheck := openAIIQStickyYieldTargetMaxTier(sticky); !shouldCheck {
		return false
	}
	if NormalizeOpenAICompatiblePlatform(platform) != PlatformOpenAI {
		return false
	}
	accounts, err := s.listSchedulableAccountsForRequest(ctx, groupID, platform, requestedModel, requireCompact, excludedIDs)
	if err != nil || len(accounts) == 0 {
		return false
	}
	return s.openAIIQShouldYieldStickyTo(ctx, sticky, accounts, groupID, platform, requestedModel, requireCompact, excludedIDs, requiredCapability)
}


const openAIFallbackGroupMaxHops = 4

// nextOpenAIFallbackGroupID resolves the next active OpenAI-compatible fallback
// group configured via Group.FallbackGroupID when the current group has zero
// schedulable accounts (ErrNoAvailableAccounts).
//
// Safety invariants:
//   - Respects primaryOnlyGroupFromContext (multi-group disabled restriction).
//   - Guards against self-loops and multi-hop cycles via visited.
//   - Requires the target fallback group to exist, be active, and use PlatformOpenAI.
func (s *OpenAIGatewayService) nextOpenAIFallbackGroupID(ctx context.Context, currentGroupID int64, visited map[int64]struct{}) (int64, bool) {
	if s == nil || s.schedulerSnapshot == nil || currentGroupID <= 0 {
		return 0, false
	}
	if _, restricted := primaryOnlyGroupFromContext(ctx); restricted {
		return 0, false
	}
	current, err := s.schedulerSnapshot.GetGroupByIDLite(ctx, currentGroupID)
	if err != nil || current == nil || current.FallbackGroupID == nil || *current.FallbackGroupID <= 0 {
		return 0, false
	}
	nextID := *current.FallbackGroupID
	if nextID == currentGroupID {
		return 0, false
	}
	if visited != nil {
		if _, seen := visited[nextID]; seen {
			return 0, false
		}
	}
	target, err := s.schedulerSnapshot.GetGroupByIDLite(ctx, nextID)
	if err != nil || target == nil || target.Status != StatusActive {
		return 0, false
	}
	if target.Platform != PlatformOpenAI {
		return 0, false
	}
	return nextID, true
}


// openAIAccountMatchesGroupOrFallback reports whether account belongs to
// groupID directly OR to an active OpenAI fallback group reachable from
// groupID via Group.FallbackGroupID (bounded by openAIFallbackGroupMaxHops).
// Hot path (direct membership) incurs zero DB/snapshot lookups.
func (s *OpenAIGatewayService) openAIAccountMatchesGroupOrFallback(ctx context.Context, account *Account, groupID int64) bool {
	if account == nil || groupID <= 0 {
		return false
	}
	if slices.Contains(account.GroupIDs, groupID) {
		return true
	}
	if s == nil {
		return false
	}
	visited := map[int64]struct{}{groupID: {}}
	currentID := groupID
	for hop := 0; hop < openAIFallbackGroupMaxHops; hop++ {
		nextID, ok := s.nextOpenAIFallbackGroupID(ctx, currentID, visited)
		if !ok {
			break
		}
		if slices.Contains(account.GroupIDs, nextID) {
			return true
		}
		visited[nextID] = struct{}{}
		currentID = nextID
	}
	return false
}
