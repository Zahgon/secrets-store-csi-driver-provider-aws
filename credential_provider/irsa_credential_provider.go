package credential_provider

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials/stscreds"
)

// csiTokenFetcher implements stscreds.IdentityTokenRetriever using a pre-fetched CSI token.
type csiTokenFetcher struct {
	token string
}

func (f *csiTokenFetcher) GetIdentityToken() ([]byte, error) {
	_ = "STUB: not implemented"
	return nil,

		// IRSACredentialProvider implements CredentialProvider using IAM Roles for Service Accounts
		nil
}

type IRSACredentialProvider struct {
	region  string
	roleArn string
	appID   string
	fetcher stscreds.IdentityTokenRetriever
}

// NewIRSACredentialProvider creates a credential provider for IRSA authentication.
// Callers must ensure region, roleArn, and token are non-empty.
func NewIRSACredentialProvider(region, roleArn, appID, token string) (ConfigProvider, error) {
	_ = "STUB: not implemented"
	return *new(ConfigProvider), nil
}

func (p *IRSACredentialProvider) GetAWSConfig(ctx context.Context) (aws.Config, error) {
	_ = "STUB: not implemented"
	return *new(aws.Config), nil
}
