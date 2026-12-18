package service

import "strings"

var openAIChatGPTSafeMappingGroupNames = map[string]struct{}{
	"gpt plus":     {},
	"gpt-pro":      {},
	"gpt pro":      {},
	"gpt 满血号池": {},
}

var openAIChatGPTSafeModelMapping = map[string]string{
	"gpt-5.2":                    "gpt-5.6-sol",
	"gpt-5.2-2025-12-11":         "gpt-5.6-sol",
	"gpt-5.2-chat-latest":        "gpt-5.6-sol",
	"gpt-5.2-pro":                "gpt-5.6-sol",
	"gpt-5.2-pro-2025-12-11":     "gpt-5.6-sol",
	"gpt-5.1-codex":              "gpt-5.6-sol",
	"gpt-5.1-codex-max":          "gpt-5.6-sol",
	"gpt-5.1-codex-mini":         "gpt-5.6-sol",
	"gpt-5.2-codex":              "gpt-5.6-sol",
	"gpt-5-codex":                "gpt-5.6-sol",
	"codex-mini-latest":          "gpt-5.6-sol",
	"gpt-5.3-codex":              "gpt-5.6-sol",
	"gpt-5.3-codex-spark":        "gpt-5.6-sol",
	"gpt-5.3-codex-spark-high":   "gpt-5.6-sol",
	"gpt-5.3-codex-spark-low":    "gpt-5.6-sol",
	"gpt-5.3-codex-spark-medium": "gpt-5.6-sol",
	"gpt-5.3-codex-spark-xhigh":  "gpt-5.6-sol",
	"gpt-5.4":                    "gpt-5.6-sol",
	"gpt-5.4-2026-03-05":         "gpt-5.6-sol",
	"gpt-5.4-chat-latest":        "gpt-5.6-sol",
	"gpt-5.4-mini":               "gpt-5.4-mini",
	"gpt-5.5":                    "gpt-5.5",
	"gpt-5.6":                    "gpt-5.6",
	"gpt-5.6-sol":                "gpt-5.6-sol",
	"gpt-5.6-terra":              "gpt-5.6-terra",
	"gpt-5.6-luna":               "gpt-5.6-luna",
	"codex-auto-review":          "codex-auto-review",
	"gpt-image-1":                "gpt-image-1",
	"gpt-image-1.5":              "gpt-image-1.5",
	"gpt-image-2":                "gpt-image-2",
}

func applyOpenAIChatGPTSafeModelMapping(account *Account, groupIDs []int64, groupsByID map[int64]*Group) {
	if account == nil || account.Platform != PlatformOpenAI || account.Type != AccountTypeOAuth {
		return
	}
	if account.IsCredentialShadow() && account.QuotaDimensionOrDefault() == QuotaDimensionSpark {
		return
	}
	if !includesOpenAIChatGPTSafeMappingGroup(groupIDs, groupsByID) {
		return
	}
	if account.Credentials == nil {
		account.Credentials = map[string]any{}
	}

	mapping := map[string]any{}
	if existing, ok := account.Credentials["model_mapping"].(map[string]any); ok {
		for key, value := range existing {
			mapping[key] = value
		}
	} else if existing, ok := account.Credentials["model_mapping"].(map[string]string); ok {
		for key, value := range existing {
			mapping[key] = value
		}
	}
	for key, value := range openAIChatGPTSafeModelMapping {
		mapping[key] = value
	}
	account.Credentials["model_mapping"] = mapping
}

func includesOpenAIChatGPTSafeMappingGroup(groupIDs []int64, groupsByID map[int64]*Group) bool {
	if len(groupIDs) == 0 || len(groupsByID) == 0 {
		return false
	}
	for _, groupID := range groupIDs {
		group := groupsByID[groupID]
		if group == nil {
			continue
		}
		normalizedName := strings.ToLower(strings.TrimSpace(group.Name))
		if group.Platform == PlatformOpenAI {
			if _, ok := openAIChatGPTSafeMappingGroupNames[normalizedName]; ok {
				return true
			}
		}
	}
	return false
}
