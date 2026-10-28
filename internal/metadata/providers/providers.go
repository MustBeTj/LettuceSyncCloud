package providers

import "context"

type Provider string

const (
	ProviderTVDB Provider = "tvdb"
)

type ProviderCredentials struct {
	APIKey      string
	AccessToken *string
}

type TokenStore interface {
	GetProviderCredentials(ctx context.Context, provider Provider) (*ProviderCredentials, error)
	UpdateProviderAccessToken(ctx context.Context, provider Provider, accessToken string) error
}
