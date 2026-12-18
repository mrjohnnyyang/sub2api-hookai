package service

import "strings"

// openAIPlusDefaultAccountPriority is the default account priority for
// ChatGPT Plus OAuth accounts. Lower values are selected first by the
// scheduler.
const openAIPlusDefaultAccountPriority = 20

const openAIFreeDefaultAccountPriority = 200
const openAIProDefaultAccountPriority = 100

// normalizeOpenAIAccountPriority sets the initial priority of Free accounts,
// including imported priorities. Plus retains its existing default handling.
// Subsequent manual priority edits are not normalized.
func normalizeOpenAIAccountPriority(platform, accountType string, credentials map[string]any, priority int) int {
	if platform != PlatformOpenAI || accountType != AccountTypeOAuth {
		return priority
	}
	planType, _ := credentials["plan_type"].(string)
	if strings.TrimSpace(planType) == "" {
		planType, _ = credentials["chatgpt_plan_type"].(string)
	}
	if strings.EqualFold(strings.TrimSpace(planType), "free") {
		return openAIFreeDefaultAccountPriority
	}
	plan := strings.NewReplacer("_", "", "-", "", " ", "").Replace(strings.ToLower(strings.TrimSpace(planType)))
	if plan == "pro" || plan == "prolite" || plan == "promax" || plan == "chatgptpro" {
		if priority == 0 || priority == 1 || priority == 50 {
			return openAIProDefaultAccountPriority
		}
		return priority
	}
	if !strings.EqualFold(strings.TrimSpace(planType), "plus") {
		return priority
	}
	// 1 was the web form default, 50 the import/API default, and 8 the previous
	// local Plus default. Preserve other explicitly chosen priorities.
	if priority == 0 || priority == 1 || priority == 8 || priority == 50 {
		return openAIPlusDefaultAccountPriority
	}
	return priority
}
