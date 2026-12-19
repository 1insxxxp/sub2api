//go:build unit

package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAuthService_SendVerifyCodeAsync_RejectsRegisteredEmails(t *testing.T) {
	for _, tc := range []struct {
		name       string
		repo       *userRepoStub
		wantQueued int
		wantExists bool
	}{
		{name: "new email", repo: &userRepoStub{}, wantQueued: 1},
		{name: "registered email", repo: &userRepoStub{exists: true}, wantExists: true},
		{name: "registered alias", repo: &userRepoStub{aliasExists: true}, wantExists: true},
		{name: "deleted identity", repo: &userRepoStub{deletedIdentityExists: true}, wantExists: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			svc := newAuthService(tc.repo, map[string]string{SettingKeyRegistrationEnabled: "true"}, nil, nil)
			// A buffered queue without workers records delivery attempts without sending mail.
			svc.emailQueueService = &EmailQueueService{taskChan: make(chan EmailTask, 1)}
			result, err := svc.SendVerifyCodeAsync(context.Background(), "person@example.com", "zh-CN")
			if tc.wantExists {
				require.ErrorIs(t, err, ErrEmailExists)
				require.Nil(t, result)
				require.Empty(t, svc.emailQueueService.taskChan)
				return
			}
			require.NoError(t, err)
			require.Equal(t, &SendVerifyCodeResult{Countdown: 60}, result)
			require.Len(t, svc.emailQueueService.taskChan, tc.wantQueued)
			if tc.wantQueued > 0 {
				task := <-svc.emailQueueService.taskChan
				require.Equal(t, "person@example.com", task.Email)
				require.Equal(t, "zh-CN", task.Locale)
			}
		})
	}
}

func TestAuthService_SendVerifyCodeAsync_EmailPolicyDoesNotRevealRegistration(t *testing.T) {
	for _, registered := range []bool{false, true} {
		svc := newAuthService(&userRepoStub{exists: registered}, map[string]string{
			SettingKeyRegistrationEnabled:              "true",
			SettingKeyRegistrationEmailSuffixWhitelist: `["@allowed.example"]`,
		}, nil, nil)
		svc.emailQueueService = &EmailQueueService{taskChan: make(chan EmailTask, 1)}
		result, err := svc.SendVerifyCodeAsync(context.Background(), "person@blocked.example")
		require.ErrorIs(t, err, ErrEmailSuffixNotAllowed)
		require.Nil(t, result)
		require.Empty(t, svc.emailQueueService.taskChan)
	}
}

func TestAuthService_SendVerifyCodeAsync_RegistrationDisabledRemainsBlocked(t *testing.T) {
	svc := newAuthService(&userRepoStub{exists: true}, map[string]string{SettingKeyRegistrationEnabled: "false"}, nil, nil)
	result, err := svc.SendVerifyCodeAsync(context.Background(), "person@example.com")
	require.ErrorIs(t, err, ErrRegDisabled)
	require.Nil(t, result)
}

func TestAuthService_SendVerifyCodeAsync_DomainQuotaDoesNotRevealRegistration(t *testing.T) {
	for _, registered := range []bool{false, true} {
		svc := newAuthService(&userRepoStub{exists: registered, domainCounts: map[string]int{"limited.example": 1}}, map[string]string{
			SettingKeyRegistrationEnabled:                 "true",
			SettingKeyRegistrationEmailSuffixWhitelist:    `["@allowed.example"]`,
			SettingKeyRegistrationEmailDomainQuotaEnabled: "true",
		}, nil, nil)
		result, err := svc.SendVerifyCodeAsync(context.Background(), "person@limited.example")
		require.ErrorIs(t, err, ErrEmailDomainRegistrationLimit)
		require.Nil(t, result)
	}
}

func TestAuthService_SendVerifyCodeAsync_QueueFailurePreservesRegistrationChecks(t *testing.T) {
	for _, registered := range []bool{false, true} {
		svc := newAuthService(&userRepoStub{exists: registered}, map[string]string{SettingKeyRegistrationEnabled: "true"}, nil, nil)
		// A queue without capacity simulates saturation without sending any mail.
		svc.emailQueueService = &EmailQueueService{taskChan: make(chan EmailTask)}
		result, err := svc.SendVerifyCodeAsync(context.Background(), "person@example.com")
		if registered {
			require.ErrorIs(t, err, ErrEmailExists)
			require.Nil(t, result)
			continue
		}
		require.NoError(t, err)
		require.Equal(t, &SendVerifyCodeResult{Countdown: 60}, result)
	}
}

func TestAuthService_SendVerifyCodeAsync_RejectsInvalidQQBeforeDelivery(t *testing.T) {
	for _, email := range []string{"alias@qq.com", "123abc@QQ.COM", "123+tag@qq.com", "１２３@qq.com", "user@example.com"} {
		t.Run(email, func(t *testing.T) {
			svc := newAuthService(&userRepoStub{}, map[string]string{
				SettingKeyRegistrationEnabled:              "true",
				SettingKeyRegistrationQQNumericOnly:        "true",
				SettingKeyRegistrationEmailSuffixWhitelist: `["@qq.com"]`,
			}, nil, nil)
			svc.emailQueueService = &EmailQueueService{taskChan: make(chan EmailTask, 1)}
			result, err := svc.SendVerifyCodeAsync(context.Background(), email)
			require.Error(t, err)
			require.Nil(t, result)
			require.Empty(t, svc.emailQueueService.taskChan)
		})
	}
}
