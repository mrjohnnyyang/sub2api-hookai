package service

import (
	"context"
	"encoding/json"
	"strings"
	"sync/atomic"

	"github.com/gin-gonic/gin"
	"github.com/tidwall/gjson"
)

const (
	OpenAISIWCVetoReasonCompact          = "siwc_compact_unsupported"
	OpenAISIWCVetoReasonImageGen         = "siwc_image_generation_unsupported"
	OpenAISIWCVetoReasonSubagent         = "siwc_subagent_unsupported"
	OpenAISIWCVetoReasonMCP              = "siwc_mcp_unsupported"
	OpenAISIWCVetoReasonUnsupportedTool  = "siwc_unsupported_tool"
	OpenAISIWCVetoReasonUnsupportedInput = "siwc_unsupported_input_item"
	OpenAISIWCVetoReasonBackground       = "siwc_background_unsupported"
)

type openAISIWCRouteContextKey struct{}

type openAISIWCRoute struct {
	incompatibleReason string
	skipped            atomic.Bool
}

// WithOpenAISIWCCompatibility inspects an OpenAI request once before account
// selection and records whether SIWC accounts must be bypassed in favor of
// standard Codex/OAuth/API-Key accounts in the same group.
func WithOpenAISIWCCompatibility(ctx context.Context, c *gin.Context, body []byte, imageIntent bool) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	reason := OpenAISIWCIncompatibleReason(c, body, imageIntent)
	if reason == "" {
		if existing, _ := ctx.Value(openAISIWCRouteContextKey{}).(*openAISIWCRoute); existing != nil && existing.incompatibleReason != "" {
			return context.WithValue(ctx, openAISIWCRouteContextKey{}, (*openAISIWCRoute)(nil))
		}
		return ctx
	}
	return context.WithValue(ctx, openAISIWCRouteContextKey{}, &openAISIWCRoute{
		incompatibleReason: reason,
	})
}

// OpenAISIWCRouteSkippedReason returns the SIWC incompatibility reason when at
// least one SIWC account was skipped by the scheduler for this request.
func OpenAISIWCRouteSkippedReason(ctx context.Context) (string, bool) {
	if ctx == nil {
		return "", false
	}
	route, _ := ctx.Value(openAISIWCRouteContextKey{}).(*openAISIWCRoute)
	if route == nil || route.incompatibleReason == "" || !route.skipped.Load() {
		return "", false
	}
	return route.incompatibleReason, true
}

// OpenAISIWCUnsupportedMessage returns a neutral, user-facing explanation when
// no compatible non-SIWC account is available in the group for the request.
func OpenAISIWCUnsupportedMessage(reason string) string {
	switch reason {
	case OpenAISIWCVetoReasonSubagent:
		return "Current request uses Codex subagent / multi-agent capabilities unsupported by SIWC accounts, and no compatible non-SIWC account is available in this group."
	case OpenAISIWCVetoReasonMCP:
		return "Current request uses MCP tools or MCP history unsupported by SIWC accounts, and no compatible non-SIWC account is available in this group."
	case OpenAISIWCVetoReasonCompact:
		return "Current request requires /responses/compact or compaction history unsupported by SIWC accounts, and no compatible non-SIWC account is available in this group."
	case OpenAISIWCVetoReasonImageGen:
		return "Current request requires image generation unsupported by SIWC accounts, and no compatible non-SIWC account is available in this group."
	case OpenAISIWCVetoReasonUnsupportedTool:
		return "Current request declares hosted tools (such as tool_search, shell, code_interpreter, or file_search) unsupported by SIWC accounts, and no compatible non-SIWC account is available in this group."
	case OpenAISIWCVetoReasonUnsupportedInput:
		return "Current request contains local command or hosted tool history items unsupported by SIWC accounts, and no compatible non-SIWC account is available in this group."
	case OpenAISIWCVetoReasonBackground:
		return "Current request uses background execution unsupported by SIWC accounts, and no compatible non-SIWC account is available in this group."
	default:
		return "Current request is incompatible with SIWC accounts, and no compatible non-SIWC account is available in this group."
	}
}

// OpenAISIWCIncompatibleReason inspects headers, route suffix, and JSON payload
// to determine whether a request would be rejected or degraded by SIWC's
// protocol constraints (see normalizeSIWCBody and docs/openai-siwc.md).
// Ordinary text, function/custom tools, and web_search requests return "".
func OpenAISIWCIncompatibleReason(c *gin.Context, body []byte, imageIntent bool) string {
	if c != nil && openAIResponsesRequestPathSuffix(c) != "" {
		return OpenAISIWCVetoReasonCompact
	}
	if imageIntent {
		return OpenAISIWCVetoReasonImageGen
	}
	if IsCodexSubagentRequest(c, body) {
		return OpenAISIWCVetoReasonSubagent
	}
	if len(body) == 0 || !gjson.ValidBytes(body) {
		return ""
	}

	view := openAIRequestPayloadView(body)
	if !view.Exists() || !view.IsObject() {
		return ""
	}

	if bg := view.Get("background"); bg.Exists() && bg.Bool() {
		return OpenAISIWCVetoReasonBackground
	}

	if ma := view.Get("multi_agent"); ma.Exists() && ma.Type != gjson.Null {
		switch ma.Type {
		case gjson.True:
			return OpenAISIWCVetoReasonSubagent
		case gjson.JSON:
			if strings.TrimSpace(ma.Raw) != "{}" && strings.TrimSpace(ma.Raw) != "[]" {
				return OpenAISIWCVetoReasonSubagent
			}
		case gjson.String:
			if strings.TrimSpace(ma.String()) != "" {
				return OpenAISIWCVetoReasonSubagent
			}
		}
	}

	if choice := view.Get("tool_choice"); choice.IsObject() {
		if reason := openAISIWCUnsupportedToolChoiceReason(choice.Get("type").String()); reason != "" {
			return reason
		}
	}

	if tools := view.Get("tools"); tools.IsArray() {
		var toolReason string
		tools.ForEach(func(_, tool gjson.Result) bool {
			if reason := openAISIWCUnsupportedToolReason(tool); reason != "" {
				toolReason = reason
				return false
			}
			return true
		})
		if toolReason != "" {
			return toolReason
		}
	}

	if input := view.Get("input"); input.IsArray() {
		var inputReason string
		input.ForEach(func(_, item gjson.Result) bool {
			if reason := openAISIWCUnsupportedInputItemReason(item); reason != "" {
				inputReason = reason
				return false
			}
			return true
		})
		if inputReason != "" {
			return inputReason
		}
	}

	return ""
}

func openAISIWCUnsupportedToolChoiceReason(rawType string) string {
	kind := strings.ToLower(strings.TrimSpace(rawType))
	switch kind {
	case "", "function", "custom", "web_search", "web_search_preview", "allowed_tools":
		return ""
	case "image_generation":
		return OpenAISIWCVetoReasonImageGen
	case "mcp":
		return OpenAISIWCVetoReasonMCP
	default:
		return OpenAISIWCVetoReasonUnsupportedTool
	}
}

func openAISIWCUnsupportedToolReason(tool gjson.Result) string {
	if !tool.IsObject() {
		return ""
	}
	kind := strings.ToLower(strings.TrimSpace(tool.Get("type").String()))
	switch kind {
	case "function", "custom", "web_search", "web_search_preview":
		return ""
	case "namespace":
		children := tool.Get("tools")
		if !children.IsArray() {
			return ""
		}
		var childReason string
		children.ForEach(func(_, child gjson.Result) bool {
			ck := strings.ToLower(strings.TrimSpace(child.Get("type").String()))
			switch ck {
			case "function", "custom":
				return true
			case "image_generation":
				childReason = OpenAISIWCVetoReasonImageGen
				return false
			case "mcp":
				childReason = OpenAISIWCVetoReasonMCP
				return false
			default:
				childReason = OpenAISIWCVetoReasonUnsupportedTool
				return false
			}
		})
		return childReason
	case "image_generation":
		return OpenAISIWCVetoReasonImageGen
	case "mcp":
		return OpenAISIWCVetoReasonMCP
	case "":
		return ""
	default:
		return OpenAISIWCVetoReasonUnsupportedTool
	}
}

func openAISIWCUnsupportedInputItemReason(item gjson.Result) string {
	if !item.IsObject() {
		return ""
	}
	kind := strings.ToLower(strings.TrimSpace(item.Get("type").String()))
	switch kind {
	case "agent_message":
		return OpenAISIWCVetoReasonSubagent
	case "mcp_call", "mcp_list_tools", "mcp_approval_request", "mcp_approval_response":
		return OpenAISIWCVetoReasonMCP
	case "tool_search_call", "tool_search_output", "additional_tools":
		return OpenAISIWCVetoReasonUnsupportedTool
	case "compaction", "compaction_summary", "compaction_trigger":
		return OpenAISIWCVetoReasonCompact
	case "local_shell_call", "local_shell_call_output",
		"shell_call", "shell_call_output",
		"apply_patch_call", "apply_patch_call_output",
		"computer_call", "computer_call_output",
		"code_interpreter_call", "file_search_call",
		"image_generation_call":
		return OpenAISIWCVetoReasonUnsupportedInput
	default:
		return ""
	}
}

func accountRoutesViaSIWC(account *Account) bool {
	if account == nil {
		return false
	}
	if account.IsSIWCEnabled() {
		return true
	}
	if !account.HasManagedOpenAIConnections() || account.AuthConnectionID != "" {
		return false
	}
	raw, err := json.Marshal(account.Extra["openai_auth_connections"])
	if err != nil {
		return false
	}
	var connections []*OpenAIAuthConnection
	if json.Unmarshal(raw, &connections) != nil || len(connections) == 0 {
		return false
	}
	for _, conn := range connections {
		if conn != nil && conn.Preferred && conn.Status == "active" {
			return conn.Kind == "siwc"
		}
	}
	hasActive := false
	for _, conn := range connections {
		if conn == nil || conn.Status != "active" {
			continue
		}
		hasActive = true
		if conn.Kind != "siwc" {
			return false
		}
	}
	return hasActive
}

func openAISIWCRequestVetoReason(
	ctx context.Context,
	account *Account,
	requireCompact bool,
	requiredCapability OpenAIEndpointCapability,
) (bool, string) {
	if !accountRoutesViaSIWC(account) {
		return false, ""
	}
	route, _ := ctx.Value(openAISIWCRouteContextKey{}).(*openAISIWCRoute)
	if requireCompact || requiredCapability == OpenAIEndpointCapabilityResponsesCompact {
		if route != nil {
			route.skipped.Store(true)
		}
		return true, OpenAISIWCVetoReasonCompact
	}
	if route != nil && route.incompatibleReason != "" {
		route.skipped.Store(true)
		return true, route.incompatibleReason
	}
	return false, ""
}
