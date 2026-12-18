package repository

import (
	"context"
	"encoding/json"
	"strconv"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/pkg/openai"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/imroc/req/v3"
)

// NewOpenAIOAuthClient creates a new OpenAI OAuth client
func NewOpenAIOAuthClient() service.OpenAIOAuthClient {
	return &openaiOAuthService{tokenURL: openai.TokenURL}
}

type openaiOAuthService struct {
	tokenURL string
}

func (s *openaiOAuthService) tokenURLForClient(clientID string) string {
	if clientID != openai.ExcelClientID {
		return s.tokenURL
	}
	u, err := url.Parse(s.tokenURL)
	if err != nil {
		return s.tokenURL
	}
	query := u.Query()
	query.Set("unified", "true")
	u.RawQuery = query.Encode()
	return u.String()
}

func (s *openaiOAuthService) ExchangeCode(ctx context.Context, code, codeVerifier, redirectURI, proxyURL, clientID string) (*openai.TokenResponse, error) {
	client, err := createOpenAIReqClient(proxyURL)
	if err != nil {
		return nil, infraerrors.Newf(http.StatusBadGateway, "OPENAI_OAUTH_CLIENT_INIT_FAILED", "create HTTP client: %v", err)
	}

	if redirectURI == "" {
		redirectURI = openai.DefaultRedirectURI
	}
	clientID = strings.TrimSpace(clientID)
	if clientID == "" {
		clientID = openai.ClientID
	}

	formData := url.Values{}
	formData.Set("grant_type", "authorization_code")
	formData.Set("client_id", clientID)
	formData.Set("code", code)
	formData.Set("redirect_uri", redirectURI)
	formData.Set("code_verifier", codeVerifier)

	var tokenResp openai.TokenResponse

	request := client.R().
		SetContext(ctx).
		SetFormDataFromValues(formData).
		SetSuccessResult(&tokenResp)
	if clientID != openai.ExcelClientID {
		authUA, authOriginator := service.CodexCanonicalAuthIdentity()
		request.SetHeader("User-Agent", authUA).SetHeader("originator", authOriginator)
	}
	resp, err := request.Post(s.tokenURLForClient(clientID))

	if err != nil {
		if shouldReturnOpenAINoProxyHint(ctx, proxyURL, err) {
			return nil, newOpenAINoProxyHintError(err)
		}
		return nil, infraerrors.Newf(http.StatusBadGateway, "OPENAI_OAUTH_REQUEST_FAILED", "request failed: %v", err)
	}

	if !resp.IsSuccessState() {
		if clientID == openai.ExcelClientID {
			return nil, infraerrors.Newf(http.StatusBadGateway, "OPENAI_OAUTH_TOKEN_EXCHANGE_FAILED", "Excel OAuth token exchange failed: status %d", resp.StatusCode)
		}
		return nil, newOpenAIOAuthUpstreamError("OPENAI_OAUTH_TOKEN_EXCHANGE_FAILED", "token exchange", resp)
	}

	return &tokenResp, nil
}

func (s *openaiOAuthService) RefreshToken(ctx context.Context, refreshToken, proxyURL string) (*openai.TokenResponse, error) {
	return s.RefreshTokenWithClientID(ctx, refreshToken, proxyURL, "")
}

func (s *openaiOAuthService) RefreshTokenWithClientID(ctx context.Context, refreshToken, proxyURL string, clientID string) (*openai.TokenResponse, error) {
	// 调用方应始终传入正确的 client_id；为兼容旧数据，未指定时默认使用 OpenAI ClientID
	clientID = strings.TrimSpace(clientID)
	if clientID == "" {
		clientID = openai.ClientID
	}
	return s.refreshTokenWithClientID(ctx, refreshToken, proxyURL, clientID)
}

func (s *openaiOAuthService) refreshTokenWithClientID(ctx context.Context, refreshToken, proxyURL, clientID string) (*openai.TokenResponse, error) {
	client, err := createOpenAIReqClient(proxyURL)
	if err != nil {
		return nil, infraerrors.Newf(http.StatusBadGateway, "OPENAI_OAUTH_CLIENT_INIT_FAILED", "create HTTP client: %v", err)
	}

	formData := url.Values{}
	formData.Set("grant_type", "refresh_token")
	formData.Set("refresh_token", refreshToken)
	formData.Set("client_id", clientID)
	if clientID != openai.ExcelClientID {
		formData.Set("scope", openai.RefreshScopes)
	}

	var tokenResp openai.TokenResponse

	request := client.R().
		SetContext(ctx).
		SetFormDataFromValues(formData).
		SetSuccessResult(&tokenResp)
	if clientID != openai.ExcelClientID {
		authUA, authOriginator := service.CodexCanonicalAuthIdentity()
		request.SetHeader("User-Agent", authUA).SetHeader("originator", authOriginator)
	}
	resp, err := request.Post(s.tokenURLForClient(clientID))

	if err != nil {
		if shouldReturnOpenAINoProxyHint(ctx, proxyURL, err) {
			return nil, newOpenAINoProxyHintError(err)
		}
		return nil, infraerrors.Newf(http.StatusBadGateway, "OPENAI_OAUTH_REQUEST_FAILED", "request failed: %v", err)
	}

	if !resp.IsSuccessState() {
		return nil, service.NewCredentialOperationRefreshError(resp.StatusCode, []byte(resp.String()))
	}

	return &tokenResp, nil
}

func createOpenAIReqClient(proxyURL string) (*req.Client, error) {
	return getSharedReqClient(reqClientOptions{
		ProxyURL: proxyURL,
		Timeout:  25 * time.Second,
	})
}

func shouldReturnOpenAINoProxyHint(ctx context.Context, proxyURL string, err error) bool {
	if strings.TrimSpace(proxyURL) != "" || err == nil {
		return false
	}
	if ctx != nil && ctx.Err() != nil {
		return false
	}
	return !errors.Is(err, context.Canceled)
}

func newOpenAINoProxyHintError(cause error) error {
	return infraerrors.New(
		http.StatusBadGateway,
		"OPENAI_OAUTH_PROXY_REQUIRED",
		"OpenAI OAuth request failed: no proxy is configured and this server could not reach OpenAI directly. Select a proxy that can access OpenAI, then retry; if the authorization code has expired, regenerate the authorization URL.",
	).WithCause(cause)
}

func newOpenAIOAuthUpstreamError(reason, operation string, resp *req.Response) error {
	statusCode := 0
	body := ""
	if resp != nil {
		statusCode = resp.StatusCode
		body = resp.String()
	}

	message := formatOpenAIOAuthUpstreamMessage(operation, statusCode, body)
	metadata := map[string]string{}
	if statusCode > 0 {
		metadata["upstream_status"] = strconv.Itoa(statusCode)
	}
	if code := extractOpenAIOAuthErrorCode(body); code != "" {
		metadata["upstream_error"] = code
	}
	if len(metadata) == 0 {
		metadata = nil
	}

	return infraerrors.New(http.StatusBadGateway, reason, message).WithMetadata(metadata)
}

func formatOpenAIOAuthUpstreamMessage(operation string, statusCode int, body string) string {
	prefix := operation + " failed"
	if statusCode > 0 {
		prefix += ": upstream status " + strconv.Itoa(statusCode)
	}
	if strings.TrimSpace(body) == "" {
		return prefix
	}

	if isLikelyCloudflareHTML(body) {
		return prefix + "; upstream returned a Cloudflare/origin error page. Check the selected proxy or retry later."
	}
	if code := extractOpenAIOAuthErrorCode(body); code != "" {
		return prefix + "; upstream error: " + code
	}
	if msg := extractOpenAIOAuthErrorMessage(body); msg != "" {
		return prefix + "; upstream message: " + truncateOpenAIOAuthMessage(msg, 240)
	}
	if isLikelyHTML(body) {
		return prefix + "; upstream returned a non-JSON error page. Check the selected proxy or retry later."
	}
	return prefix + "; body: " + truncateOpenAIOAuthMessage(strings.TrimSpace(body), 240)
}

func extractOpenAIOAuthErrorCode(body string) string {
	payload := parseOpenAIOAuthErrorPayload(body)
	if payload == nil {
		return ""
	}
	if code, ok := payload["code"].(string); ok {
		return strings.TrimSpace(code)
	}
	if errObj, ok := payload["error"].(map[string]any); ok {
		if code, ok := errObj["code"].(string); ok {
			return strings.TrimSpace(code)
		}
		if typ, ok := errObj["type"].(string); ok {
			return strings.TrimSpace(typ)
		}
	}
	if code, ok := payload["error"].(string); ok {
		return strings.TrimSpace(code)
	}
	return ""
}

func extractOpenAIOAuthErrorMessage(body string) string {
	payload := parseOpenAIOAuthErrorPayload(body)
	if payload == nil {
		return ""
	}
	if message, ok := payload["message"].(string); ok {
		return strings.TrimSpace(message)
	}
	if errObj, ok := payload["error"].(map[string]any); ok {
		if message, ok := errObj["message"].(string); ok {
			return strings.TrimSpace(message)
		}
	}
	if errText, ok := payload["error"].(string); ok {
		return strings.TrimSpace(errText)
	}
	return ""
}

func parseOpenAIOAuthErrorPayload(body string) map[string]any {
	body = strings.TrimSpace(body)
	if body == "" || !strings.HasPrefix(body, "{") {
		return nil
	}
	var payload map[string]any
	if err := json.Unmarshal([]byte(body), &payload); err != nil {
		return nil
	}
	return payload
}

func isLikelyCloudflareHTML(body string) bool {
	lower := strings.ToLower(body)
	return strings.Contains(lower, "cloudflare") ||
		strings.Contains(lower, "cf-error") ||
		strings.Contains(lower, "the origin web server returned an invalid or incomplete response") ||
		strings.Contains(lower, "just a moment")
}

func isLikelyHTML(body string) bool {
	trimmed := strings.TrimSpace(strings.ToLower(body))
	return strings.HasPrefix(trimmed, "<!doctype html") ||
		strings.HasPrefix(trimmed, "<html") ||
		strings.Contains(trimmed, "<body")
}

func truncateOpenAIOAuthMessage(s string, limit int) string {
	s = strings.TrimSpace(s)
	if len(s) <= limit {
		return s
	}
	return s[:limit] + "...(" + strconv.Itoa(len(s)-limit) + " more)"
}
