package service

import (
	"context"
	"net/url"
	"strings"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

var (
	ErrWalletTokenFillInvalid  = infraerrors.BadRequest("WALLET_TOKEN_FILL_INVALID", "wallet token fill parameters are invalid")
	ErrWalletTokenFillNotFound = infraerrors.NotFound("WALLET_TOKEN_FILL_ACCOUNT_NOT_FOUND", "eligible account not found")
)

type WalletTokenFillPreview struct {
	AccountID     int64  `json:"account_id"`
	BaseURL       string `json:"base_url"`
	MatchedCount  int64  `json:"matched_count"`
	BlankCount    int64  `json:"blank_count"`
	ExistingCount int64  `json:"existing_count"`
}

type WalletTokenFillResult struct {
	UpdatedCount int64 `json:"updated_count"`
	SkippedCount int64 `json:"skipped_count"`
}

// WalletTokenFillRepository keeps this credential-specific write separate from
// full credentials replacement so concurrent account edits cannot be lost.
type WalletTokenFillRepository interface {
	PreviewWalletTokenFill(context.Context, int64) (*WalletTokenFillPreview, error)
	FillWalletAccessTokenByBaseURL(context.Context, int64, string) (*WalletTokenFillResult, error)
}

type walletAccessTokenReuseRepository interface {
	FindReusableWalletAccessToken(context.Context, string) (string, bool, error)
}

type WalletTokenFillAdminService interface {
	PreviewWalletTokenFill(context.Context, int64) (*WalletTokenFillPreview, error)
	FillWalletAccessToken(context.Context, int64, string) (*WalletTokenFillResult, error)
}

func NormalizeWalletTokenBaseURL(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Scheme == "" || parsed.Hostname() == "" {
		return "", ErrWalletTokenFillInvalid
	}
	parsed.Scheme = strings.ToLower(parsed.Scheme)
	if (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.User != nil || parsed.Fragment != "" {
		return "", ErrWalletTokenFillInvalid
	}
	parsed.Host = strings.ToLower(parsed.Host)
	parsed.Path = strings.TrimRight(parsed.Path, "/")
	parsed.RawPath = strings.TrimRight(parsed.RawPath, "/")
	return parsed.String(), nil
}

func DisplayWalletTokenBaseURL(raw string) string {
	parsed, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	parsed.RawQuery = ""
	parsed.ForceQuery = false
	return parsed.String()
}

func walletCredentialString(credentials map[string]any, key string) string {
	value, _ := credentials[key].(string)
	return value
}

func inheritWalletAccessToken(ctx context.Context, repo AccountRepository, accountType string, credentials map[string]any) (map[string]any, error) {
	if accountType != AccountTypeAPIKey && accountType != AccountTypeUpstream {
		return credentials, nil
	}
	if strings.TrimSpace(walletCredentialString(credentials, walletAccessTokenCredentialKey)) != "" {
		return credentials, nil
	}
	baseURL := strings.TrimSpace(walletCredentialString(credentials, "base_url"))
	if _, err := NormalizeWalletTokenBaseURL(baseURL); err != nil {
		return credentials, nil
	}
	repoWithTokenReuse, ok := repo.(walletAccessTokenReuseRepository)
	if !ok {
		return credentials, nil
	}
	token, found, err := repoWithTokenReuse.FindReusableWalletAccessToken(ctx, baseURL)
	if err != nil || !found || strings.TrimSpace(token) == "" {
		return credentials, err
	}
	if credentials == nil {
		credentials = make(map[string]any, 1)
	}
	credentials[walletAccessTokenCredentialKey] = token
	return credentials, nil
}

func (s *adminServiceImpl) PreviewWalletTokenFill(ctx context.Context, accountID int64) (*WalletTokenFillPreview, error) {
	repo, ok := s.accountRepo.(WalletTokenFillRepository)
	if !ok {
		return nil, ErrWalletTokenFillInvalid
	}
	return repo.PreviewWalletTokenFill(ctx, accountID)
}

func (s *adminServiceImpl) FillWalletAccessToken(ctx context.Context, accountID int64, token string) (*WalletTokenFillResult, error) {
	if strings.TrimSpace(token) == "" {
		return nil, ErrWalletTokenFillInvalid
	}
	repo, ok := s.accountRepo.(WalletTokenFillRepository)
	if !ok {
		return nil, ErrWalletTokenFillInvalid
	}
	return repo.FillWalletAccessTokenByBaseURL(ctx, accountID, strings.TrimSpace(token))
}
