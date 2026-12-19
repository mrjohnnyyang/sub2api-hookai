package service

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/pkg/openai_compat"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

func TestShouldPreserveThirdPartyNoneReasoningEffort(t *testing.T) {
	agentRouter := &Account{
		Platform: PlatformOpenAI,
		Type:     AccountTypeAPIKey,
		Credentials: map[string]any{
			"base_url": "https://agentrouter.org",
			"api_key":  "sk-test",
			"model_mapping": map[string]any{
				"agentrouter/deepseek-v4.1-flash": "deepseek-v4.1-flash",
				"custom-fast-alias":               "deepseek-v4.1-flash",
			},
		},
	}
	require.True(t, shouldPreserveThirdPartyNoneReasoningEffort(agentRouter, "agentrouter/deepseek-v4.1-flash"))
	require.True(t, shouldPreserveThirdPartyNoneReasoningEffort(agentRouter, "deepseek-v4.1-flash"))
	require.True(t, shouldPreserveThirdPartyNoneReasoningEffort(agentRouter, "custom-fast-alias"))
	require.False(t, shouldPreserveThirdPartyNoneReasoningEffort(agentRouter, "gpt-6.1-sol"))
	require.False(t, shouldPreserveThirdPartyNoneReasoningEffort(agentRouter, "gpt-6.3-astra"))

	optIn := &Account{
		Platform: PlatformOpenAI,
		Type:     AccountTypeAPIKey,
		Credentials: map[string]any{
			"base_url": "https://compat.example/v1",
		},
		Extra: map[string]any{
			openAIPreserveNoneReasoningEffortExtraKey: true,
		},
	}
	require.True(t, shouldPreserveThirdPartyNoneReasoningEffort(optIn, "gpt-6.1-sol"))

	optOut := &Account{
		Platform: PlatformOpenAI,
		Type:     AccountTypeAPIKey,
		Credentials: map[string]any{
			"base_url": "https://compat.example/v1",
		},
		Extra: map[string]any{
			openAIPreserveNoneReasoningEffortExtraKey: false,
		},
	}
	require.False(t, shouldPreserveThirdPartyNoneReasoningEffort(optOut, "deepseek-v4.1-flash"))
}

func TestFilterOpenAIResponsesNoneReasoningEffortForAccount_DeepSeekAndOptIn(t *testing.T) {
	agentRouter := &Account{
		Platform: PlatformOpenAI,
		Type:     AccountTypeAPIKey,
		Credentials: map[string]any{
			"base_url": "https://agentrouter.org",
			"model_mapping": map[string]any{
				"agentrouter/deepseek-v4.1-flash": "deepseek-v4.1-flash",
			},
		},
	}

	dsBody := []byte(`{"model":"agentrouter/deepseek-v4.1-flash","reasoning":{"effort":"none","summary":"auto"},"reasoning_effort":"none"}`)
	got, err := filterOpenAIResponsesNoneReasoningEffortForAccount(agentRouter, dsBody)
	require.NoError(t, err)
	require.Equal(t, "none", gjson.GetBytes(got, "reasoning.effort").String())
	require.Equal(t, "none", gjson.GetBytes(got, "reasoning_effort").String())

	gptBody := []byte(`{"model":"gpt-6.1-sol","reasoning":{"effort":"none","summary":"auto"},"reasoning_effort":"none"}`)
	gotGPT, err := filterOpenAIResponsesNoneReasoningEffortForAccount(agentRouter, gptBody)
	require.NoError(t, err)
	require.False(t, gjson.GetBytes(gotGPT, "reasoning.effort").Exists())
	require.False(t, gjson.GetBytes(gotGPT, "reasoning_effort").Exists())
	require.Equal(t, "auto", gjson.GetBytes(gotGPT, "reasoning.summary").String())
}

func TestForwardAsChatCompletions_ThirdPartyDeepSeekPreservesNoneEffortEndToEnd(t *testing.T) {
	gin.SetMode(gin.TestMode)

	sseResp := strings.Join([]string{
		`event: response.created`,
		`data: {"type":"response.created","response":{"id":"resp_ds_none","model":"deepseek-v4.1-flash"}}`,
		``,
		`event: response.output_text.delta`,
		`data: {"type":"response.output_text.delta","delta":"391"}`,
		``,
		`event: response.completed`,
		`data: {"type":"response.completed","response":{"id":"resp_ds_none","model":"deepseek-v4.1-flash","status":"completed","output":[],"usage":{"input_tokens":10,"output_tokens":2,"total_tokens":12}}}`,
		``,
	}, "\n")

	makeAccount := func() *Account {
		return &Account{
			ID:       83840,
			Name:     "AgentRouter",
			Platform: PlatformOpenAI,
			Type:     AccountTypeAPIKey,
			Status:   StatusActive,
			Credentials: map[string]any{
				"base_url": "https://agentrouter.org",
				"api_key":  "sk-agentrouter-test",
				"model_mapping": map[string]any{
					"agentrouter/deepseek-v4.1-flash": "deepseek-v4.1-flash",
					"gpt-6.1-sol":                     "gpt-6.1-sol",
				},
			},
			Extra: map[string]any{
				openai_compat.ExtraKeyResponsesMode: string(openai_compat.ResponsesSupportModeForceResponses),
			},
		}
	}

	t.Run("chat_completions deepseek preserves reasoning.effort=none end-to-end", func(t *testing.T) {
		upstream := &httpUpstreamRecorder{resp: &http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": []string{"text/event-stream"}},
			Body:       io.NopCloser(strings.NewReader(sseResp)),
		}}
		svc := &OpenAIGatewayService{
			cfg:          &config.Config{},
			httpUpstream: upstream,
		}
		body := []byte(`{"model":"agentrouter/deepseek-v4.1-flash","reasoning_effort":"none","stream":false,"messages":[{"role":"user","content":"17*23?"}]}`)
		rec := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(rec)
		c.Request = httptest.NewRequest(http.MethodPost, "/v1/chat/completions", bytes.NewReader(body))
		c.Request.Header.Set("Content-Type", "application/json")

		result, err := svc.ForwardAsChatCompletions(context.Background(), c, makeAccount(), body, "", "")
		require.NoError(t, err)
		require.NotNil(t, result)
		require.Equal(t, "deepseek-v4.1-flash", gjson.GetBytes(upstream.lastBody, "model").String())
		require.Equal(t, "none", gjson.GetBytes(upstream.lastBody, "reasoning.effort").String())
		require.Equal(t, "391", gjson.GetBytes(rec.Body.Bytes(), "choices.0.message.content").String())
	})

	t.Run("responses deepseek preserves reasoning.effort=none end-to-end", func(t *testing.T) {
		upstream := &httpUpstreamRecorder{resp: &http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": []string{"text/event-stream"}},
			Body:       io.NopCloser(strings.NewReader(sseResp)),
		}}
		svc := &OpenAIGatewayService{
			cfg:          &config.Config{},
			httpUpstream: upstream,
		}
		body := []byte(`{"model":"agentrouter/deepseek-v4.1-flash","reasoning":{"effort":"none"},"stream":true,"input":"17*23?"}`)
		rec := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(rec)
		c.Request = httptest.NewRequest(http.MethodPost, "/v1/responses", bytes.NewReader(body))
		c.Request.Header.Set("Content-Type", "application/json")

		result, err := svc.Forward(context.Background(), c, makeAccount(), body)
		require.NoError(t, err)
		require.NotNil(t, result)
		require.Equal(t, "deepseek-v4.1-flash", gjson.GetBytes(upstream.lastBody, "model").String())
		require.Equal(t, "none", gjson.GetBytes(upstream.lastBody, "reasoning.effort").String())
	})

	t.Run("chat_completions non-deepseek third-party gpt-6.1-sol still normalizes none to low", func(t *testing.T) {
		upstream := &httpUpstreamRecorder{resp: &http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": []string{"text/event-stream"}},
			Body:       io.NopCloser(strings.NewReader(sseResp)),
		}}
		svc := &OpenAIGatewayService{
			cfg:          &config.Config{},
			httpUpstream: upstream,
		}
		body := []byte(`{"model":"gpt-6.1-sol","reasoning_effort":"none","stream":false,"messages":[{"role":"user","content":"hi"}]}`)
		rec := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(rec)
		c.Request = httptest.NewRequest(http.MethodPost, "/v1/chat/completions", bytes.NewReader(body))
		c.Request.Header.Set("Content-Type", "application/json")

		result, err := svc.ForwardAsChatCompletions(context.Background(), c, makeAccount(), body, "", "")
		require.NoError(t, err)
		require.NotNil(t, result)
		require.Equal(t, "gpt-6.1-sol", gjson.GetBytes(upstream.lastBody, "model").String())
		require.Equal(t, "low", gjson.GetBytes(upstream.lastBody, "reasoning.effort").String())
	})
}
