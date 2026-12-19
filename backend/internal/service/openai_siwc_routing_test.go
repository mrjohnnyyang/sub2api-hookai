package service

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func newSIWCTestGinContext(method, path string, headers map[string]string) *gin.Context {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	req := httptest.NewRequest(method, path, nil)
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	c.Request = req
	return c
}

func newSIWCTestAccount(id int64, siwc bool) *Account {
	extra := map[string]any{}
	if siwc {
		extra[OpenAISIWCEnabledKey] = true
	}
	return &Account{
		ID:          id,
		Platform:    PlatformOpenAI,
		Type:        AccountTypeOAuth,
		Status:      StatusActive,
		Schedulable: true,
		Concurrency: 5,
		Extra:       extra,
		Credentials: map[string]any{
			"access_token":       "tok",
			"chatgpt_account_id": "acct-1",
		},
	}
}

func TestOpenAISIWCIncompatibleReason_AllowedRequests(t *testing.T) {
	c := newSIWCTestGinContext(http.MethodPost, "/v1/responses", nil)
	cases := []struct {
		name string
		body string
	}{
		{
			name: "plain_text",
			body: `{"model":"gpt-6-astra","input":"hello world"}`,
		},
		{
			name: "function_and_custom_tools",
			body: `{"model":"gpt-6-astra","input":[{"type":"message","role":"user","content":"run"}],"tools":[{"type":"function","name":"get_weather"},{"type":"custom","name":"my_tool"},{"type":"web_search"}]}`,
		},
		{
			name: "namespace_with_function_and_custom",
			body: `{"model":"gpt-6-astra","input":"hi","tools":[{"type":"namespace","name":"functions","tools":[{"type":"function","name":"a"},{"type":"custom","name":"b"}]}]}`,
		},
		{
			name: "ordinary_turn_metadata_without_subagent",
			body: `{"model":"gpt-6-astra","client_metadata":{"x-codex-turn-metadata":"{\"thread_id\":\"t1\",\"turn_id\":\"turn1\"}"},"input":"hi"}`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			require.Empty(t, OpenAISIWCIncompatibleReason(c, []byte(tc.body), false))
		})
	}
}

func TestOpenAISIWCIncompatibleReason_IncompatibleRequests(t *testing.T) {
	cases := []struct {
		name        string
		path        string
		headers     map[string]string
		body        string
		imageIntent bool
		want        string
	}{
		{
			name: "compact_endpoint",
			path: "/v1/responses/compact",
			body: `{"model":"gpt-6-astra","input":[]}`,
			want: OpenAISIWCVetoReasonCompact,
		},
		{
			name:        "explicit_image_intent",
			path:        "/v1/responses",
			body:        `{"model":"gpt-6-astra","input":"draw a cat"}`,
			imageIntent: true,
			want:        OpenAISIWCVetoReasonImageGen,
		},
		{
			name:    "codex_subagent_header",
			path:    "/v1/responses",
			headers: map[string]string{"x-openai-subagent": "worker"},
			body:    `{"model":"gpt-6-astra","input":"do task"}`,
			want:    OpenAISIWCVetoReasonSubagent,
		},
		{
			name:    "codex_parent_thread_header",
			path:    "/v1/responses",
			headers: map[string]string{"x-codex-parent-thread-id": "thread-parent-1"},
			body:    `{"model":"gpt-6-astra","input":"do task"}`,
			want:    OpenAISIWCVetoReasonSubagent,
		},
		{
			name: "agent_message_input_item",
			path: "/v1/responses",
			body: `{"model":"gpt-6-astra","input":[{"type":"agent_message","author":"/root","recipient":"/root/worker","content":"inspect repo"}]}`,
			want: OpenAISIWCVetoReasonSubagent,
		},
		{
			name: "ws_envelope_agent_message",
			path: "/v1/responses",
			body: `{"type":"response.create","response":{"model":"gpt-6-astra","input":[{"type":"agent_message","content":"hi"}]}}`,
			want: OpenAISIWCVetoReasonSubagent,
		},
		{
			name: "multi_agent_flag",
			path: "/v1/responses",
			body: `{"model":"gpt-6-astra","multi_agent":true,"input":"hi"}`,
			want: OpenAISIWCVetoReasonSubagent,
		},
		{
			name: "mcp_tool_declaration",
			path: "/v1/responses",
			body: `{"model":"gpt-6-astra","input":"hi","tools":[{"type":"mcp","server_label":"docs"}]}`,
			want: OpenAISIWCVetoReasonMCP,
		},
		{
			name: "mcp_call_history",
			path: "/v1/responses",
			body: `{"model":"gpt-6-astra","input":[{"type":"mcp_call","name":"search"}]}`,
			want: OpenAISIWCVetoReasonMCP,
		},
		{
			name: "hosted_tool_search",
			path: "/v1/responses",
			body: `{"model":"gpt-6-astra","input":"hi","tools":[{"type":"tool_search"}]}`,
			want: OpenAISIWCVetoReasonUnsupportedTool,
		},
		{
			name: "namespace_with_hosted_tool",
			path: "/v1/responses",
			body: `{"model":"gpt-6-astra","input":"hi","tools":[{"type":"namespace","name":"ns","tools":[{"type":"code_interpreter"}]}]}`,
			want: OpenAISIWCVetoReasonUnsupportedTool,
		},
		{
			name: "local_shell_call_history",
			path: "/v1/responses",
			body: `{"model":"gpt-6-astra","input":[{"type":"local_shell_call","id":"call_1"}]}`,
			want: OpenAISIWCVetoReasonUnsupportedInput,
		},
		{
			name: "compaction_history_item",
			path: "/v1/responses",
			body: `{"model":"gpt-6-astra","input":[{"type":"compaction_trigger"}]}`,
			want: OpenAISIWCVetoReasonCompact,
		},
		{
			name: "background_true",
			path: "/v1/responses",
			body: `{"model":"gpt-6-astra","background":true,"input":"long job"}`,
			want: OpenAISIWCVetoReasonBackground,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := newSIWCTestGinContext(http.MethodPost, tc.path, tc.headers)
			got := OpenAISIWCIncompatibleReason(c, []byte(tc.body), tc.imageIntent)
			require.Equal(t, tc.want, got)
		})
	}
}

func TestMixedPoolSchedulerBypassesSIWCForIncompatibleRequests(t *testing.T) {
	sched := &defaultOpenAIAccountScheduler{}
	siwcAcc := newSIWCTestAccount(101, true)
	codexAcc := newSIWCTestAccount(102, false)

	// 1. Subagent request: SIWC vetoed, normal Codex account admitted
	subagentGin := newSIWCTestGinContext(http.MethodPost, "/v1/responses", map[string]string{
		"x-openai-subagent": "explorer",
	})
	subagentBody := []byte(`{"model":"gpt-6-astra","input":[{"type":"agent_message","content":"scan files"}]}`)
	subagentCtx := WithOpenAISIWCCompatibility(context.Background(), subagentGin, subagentBody, false)

	req := OpenAIAccountScheduleRequest{
		Platform:           PlatformOpenAI,
		RequestedModel:     "gpt-6-astra",
		RequiredCapability: OpenAIEndpointCapabilityChatCompletions,
	}

	okSIWC, reasonSIWC := sched.isAccountRequestCompatibleReason(subagentCtx, siwcAcc, req)
	require.False(t, okSIWC)
	require.Equal(t, OpenAISIWCVetoReasonSubagent, reasonSIWC)
	skippedReason, skipped := OpenAISIWCRouteSkippedReason(subagentCtx)
	require.True(t, skipped)
	require.Equal(t, OpenAISIWCVetoReasonSubagent, skippedReason)

	okCodex, reasonCodex := sched.isAccountRequestCompatibleReason(subagentCtx, codexAcc, req)
	require.True(t, okCodex)
	require.Empty(t, reasonCodex)

	// Legacy eligibility gate must match identically (used by sticky checks & DB rechecks)
	require.False(t, isOpenAICompatibleAccountEligibleForRequest(subagentCtx, siwcAcc, nil, PlatformOpenAI, "gpt-6-astra", false, OpenAIEndpointCapabilityChatCompletions))
	require.True(t, isOpenAICompatibleAccountEligibleForRequest(subagentCtx, codexAcc, nil, PlatformOpenAI, "gpt-6-astra", false, OpenAIEndpointCapabilityChatCompletions))

	// 2. Ordinary plain text request: BOTH SIWC and normal Codex accounts remain eligible
	plainGin := newSIWCTestGinContext(http.MethodPost, "/v1/responses", nil)
	plainCtx := WithOpenAISIWCCompatibility(context.Background(), plainGin, []byte(`{"model":"gpt-6-astra","input":"hello"}`), false)

	okSIWCPlain, _ := sched.isAccountRequestCompatibleReason(plainCtx, siwcAcc, req)
	require.True(t, okSIWCPlain)
	okCodexPlain, _ := sched.isAccountRequestCompatibleReason(plainCtx, codexAcc, req)
	require.True(t, okCodexPlain)
	_, plainSkipped := OpenAISIWCRouteSkippedReason(plainCtx)
	require.False(t, plainSkipped)

	// 3. Compact & native image capabilities reject SIWC cleanly while admitting Codex
	require.False(t, siwcAcc.SupportsOpenAIEndpointCapability(OpenAIEndpointCapabilityResponsesCompact))
	require.True(t, codexAcc.SupportsOpenAIEndpointCapability(OpenAIEndpointCapabilityResponsesCompact))
	require.Equal(t, 0, openAICompactSupportTier(siwcAcc))
	require.Greater(t, openAICompactSupportTier(codexAcc), 0)

	require.False(t, siwcAcc.SupportsOpenAIImageCapability(OpenAIImagesCapabilityNative))
	require.False(t, siwcAcc.SupportsOpenAIImageCapability(OpenAIImagesCapabilityBasic))
	require.True(t, codexAcc.SupportsOpenAIImageCapability(OpenAIImagesCapabilityNative))
	require.True(t, siwcAcc.SupportsOpenAIImageCapability(""))

	// 4. Managed parent whose preferred active connection is SIWC is also bypassed
	managedSIWCOnly := &Account{
		ID:          103,
		Platform:    PlatformOpenAI,
		Type:        AccountTypeOAuth,
		Status:      StatusActive,
		Schedulable: true,
		Extra: map[string]any{
			"openai_connections_managed": true,
			"openai_auth_connections": []map[string]any{
				{"id": "conn-siwc", "kind": "siwc", "status": "active", "preferred": true, "capabilities": []string{"responses"}},
			},
		},
	}
	require.True(t, accountRoutesViaSIWC(managedSIWCOnly))
	vetoed, vetoReason := openAISIWCRequestVetoReason(subagentCtx, managedSIWCOnly, false, OpenAIEndpointCapabilityResponses)
	require.True(t, vetoed)
	require.Equal(t, OpenAISIWCVetoReasonSubagent, vetoReason)
}
