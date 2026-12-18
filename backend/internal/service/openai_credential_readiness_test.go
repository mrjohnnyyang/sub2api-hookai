//go:build unit

package service

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPrepareOpenAIOAuthAccountForScheduling(t *testing.T) {
	t.Run("access token is immediately schedulable", func(t *testing.T) {
		account := &Account{
			Platform:    PlatformOpenAI,
			Type:        AccountTypeOAuth,
			Schedulable: true,
			Credentials: map[string]any{"access_token": "access-token"},
		}

		require.NoError(t, prepareOpenAIOAuthAccountForScheduling(account))
		require.True(t, account.Schedulable)
		require.False(t, isOpenAIOAuthCredentialValidationPending(account))
	})

	t.Run("refresh only account is quarantined", func(t *testing.T) {
		account := &Account{
			Platform:    PlatformOpenAI,
			Type:        AccountTypeOAuth,
			Schedulable: true,
			Credentials: map[string]any{"refresh_token": "refresh-token"},
		}

		require.NoError(t, prepareOpenAIOAuthAccountForScheduling(account))
		require.False(t, account.Schedulable)
		require.True(t, isOpenAIOAuthCredentialValidationPending(account))
	})

	t.Run("missing both tokens is rejected", func(t *testing.T) {
		account := &Account{
			Platform:    PlatformOpenAI,
			Type:        AccountTypeOAuth,
			Schedulable: true,
			Credentials: map[string]any{},
		}

		err := prepareOpenAIOAuthAccountForScheduling(account)
		require.EqualError(t, err, "openai oauth account requires access_token or refresh_token")
	})
}

func TestAccountHasOpenAIAccessTokenForScheduling(t *testing.T) {
	ready := true
	notReady := false

	require.True(t, (&Account{
		Platform:    PlatformOpenAI,
		Type:        AccountTypeOAuth,
		Credentials: map[string]any{"access_token": "access-token"},
	}).HasOpenAIAccessTokenForScheduling())
	require.True(t, (&Account{
		Platform:                PlatformOpenAI,
		Type:                    AccountTypeOAuth,
		SchedulerHasAccessToken: &ready,
	}).HasOpenAIAccessTokenForScheduling())
	require.False(t, (&Account{
		Platform:                PlatformOpenAI,
		Type:                    AccountTypeOAuth,
		SchedulerHasAccessToken: &notReady,
	}).HasOpenAIAccessTokenForScheduling())
	require.False(t, (&Account{
		Platform:    PlatformOpenAI,
		Type:        AccountTypeOAuth,
		Credentials: map[string]any{"refresh_token": "refresh-token"},
	}).HasOpenAIAccessTokenForScheduling())
	require.True(t, (&Account{
		Platform: PlatformOpenAI,
		Type:     AccountTypeAPIKey,
	}).HasOpenAIAccessTokenForScheduling())
}
