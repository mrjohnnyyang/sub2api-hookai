package service

import (
	"context"
	"strings"
)

type accountIQStatusCtxKey struct{}

// AccountIQSummary holds live counts of HookAI mark-only intelligence patrol verdicts.
type AccountIQSummary struct {
	Total     int64 `json:"total"`
	Normal    int64 `json:"normal"`
	Degraded  int64 `json:"degraded"`
	Error     int64 `json:"error"`
	Unchecked int64 `json:"unchecked"`
}

// NormalizeAccountIQStatusFilter normalizes the optional ?iq_status= query parameter.
func NormalizeAccountIQStatusFilter(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "normal", "degraded", "error", "unchecked":
		return strings.ToLower(strings.TrimSpace(raw))
	default:
		return ""
	}
}

// WithAccountIQStatusFilter attaches an optional IQ status filter to ctx so ListWithFilters
// applies exact JSONB filtering without changing existing repository/service interfaces.
func WithAccountIQStatusFilter(ctx context.Context, iqStatus string) context.Context {
	normalized := NormalizeAccountIQStatusFilter(iqStatus)
	if normalized == "" {
		return ctx
	}
	return context.WithValue(ctx, accountIQStatusCtxKey{}, normalized)
}

// AccountIQStatusFilterFromContext reads the normalized IQ status filter from ctx.
func AccountIQStatusFilterFromContext(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	if v, ok := ctx.Value(accountIQStatusCtxKey{}).(string); ok {
		return NormalizeAccountIQStatusFilter(v)
	}
	return ""
}

// AccountIQSummaryProvider is optionally implemented by AccountRepository and AdminService.
type AccountIQSummaryProvider interface {
	GetAccountIQSummary(ctx context.Context, platform, accountType, status, search string, groupID int64, privacyMode, usageWindow, planType string) (*AccountIQSummary, error)
}

// GetAccountIQSummary delegates to accountRepo when it implements AccountIQSummaryProvider.
func (s *adminServiceImpl) GetAccountIQSummary(ctx context.Context, platform, accountType, status, search string, groupID int64, privacyMode, usageWindow, planType string) (*AccountIQSummary, error) {
	if provider, ok := s.accountRepo.(AccountIQSummaryProvider); ok {
		return provider.GetAccountIQSummary(ctx, platform, accountType, status, search, groupID, privacyMode, usageWindow, planType)
	}
	return &AccountIQSummary{}, nil
}


type accountUsageWindowFilterContextKey struct{}
type accountPlanTypeFilterContextKey struct{}

// WithAccountUsageWindowFilter attaches an optional OpenAI Codex usage window filter (e.g. 5h_full, 7d_available) to ctx.
func WithAccountUsageWindowFilter(ctx context.Context, usageWindow string) context.Context {
	trimmed := strings.TrimSpace(usageWindow)
	if ctx == nil || trimmed == "" {
		return ctx
	}
	return context.WithValue(ctx, accountUsageWindowFilterContextKey{}, trimmed)
}

// AccountUsageWindowFilterFromContext extracts the optional usage window filter from ctx.
func AccountUsageWindowFilterFromContext(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	v, _ := ctx.Value(accountUsageWindowFilterContextKey{}).(string)
	return strings.TrimSpace(v)
}

// WithAccountPlanTypeFilter attaches an optional credential plan_type filter to ctx.
func WithAccountPlanTypeFilter(ctx context.Context, planType string) context.Context {
	trimmed := strings.TrimSpace(planType)
	if ctx == nil || trimmed == "" {
		return ctx
	}
	if len(trimmed) > 100 {
		trimmed = trimmed[:100]
	}
	return context.WithValue(ctx, accountPlanTypeFilterContextKey{}, trimmed)
}

// AccountPlanTypeFilterFromContext extracts the optional plan_type filter from ctx.
func AccountPlanTypeFilterFromContext(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	v, _ := ctx.Value(accountPlanTypeFilterContextKey{}).(string)
	return strings.TrimSpace(v)
}
