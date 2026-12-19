package service

import (
	"errors"
	"strings"
)

const openAIOAuthCredentialValidationPendingKey = "openai_oauth_credential_validation_pending"

func prepareOpenAIOAuthAccountForScheduling(account *Account) error {
	if account == nil || !account.IsOpenAI() || account.Type != AccountTypeOAuth {
		return nil
	}
	if strings.TrimSpace(account.GetOpenAIAccessToken()) != "" {
		return nil
	}
	if strings.TrimSpace(account.GetOpenAIRefreshToken()) == "" {
		return errors.New("openai oauth account requires access_token or refresh_token")
	}

	account.Schedulable = false
	if account.Extra == nil {
		account.Extra = map[string]any{}
	}
	account.Extra[openAIOAuthCredentialValidationPendingKey] = true
	return nil
}

func isOpenAIOAuthCredentialValidationPending(account *Account) bool {
	if account == nil || account.Extra == nil {
		return false
	}
	pending, _ := account.Extra[openAIOAuthCredentialValidationPendingKey].(bool)
	return pending
}
