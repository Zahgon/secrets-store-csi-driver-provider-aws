package credential_provider

import (
	"context"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials/endpointcreds"

	awshttp "github.com/aws/aws-sdk-go-v2/aws/transport/http"
)

const (
	defaultIPv4Endpoint = "http://169.254.170.23/v1/credentials"
	defaultIPv6Endpoint = "http://[fd00:ec2::23]/v1/credentials"
)

var (
	podIdentityAgentEndpointIPv4 = defaultIPv4Endpoint
	podIdentityAgentEndpointIPv6 = defaultIPv6Endpoint
)

// csiTokenProvider implements endpointcreds.AuthTokenProvider using a pre-fetched CSI token.
type csiTokenProvider struct {
	token string
}

func (p *csiTokenProvider) GetToken() (string, error) {
	_ = "STUB: not implemented"
	return "",

		// PodIdentityCredentialProvider implements CredentialProvider using pod identity
		nil
}

type PodIdentityCredentialProvider struct {
	region               string
	preferredAddressType string
	appID                string
	fetcher              endpointcreds.AuthTokenProvider
	httpClient           *awshttp.BuildableClient
}

// NewPodIdentityCredentialProvider creates a credential provider for EKS Pod Identity.
// Callers must ensure region and token are non-empty.
func NewPodIdentityCredentialProvider(
	region, preferredAddressType string,
	podIdentityHttpTimeout *time.Duration,
	appID, token string,
) (ConfigProvider, error) {
	_ = "STUB: not implemented"
	return *new(ConfigProvider), nil
}

func parseAddressPreference(preferredAddressType string) string {
	_ = "STUB: not implemented"
	return ""
}

// Default to auto for invalid preferences

func (p *PodIdentityCredentialProvider) GetAWSConfig(ctx context.Context) (aws.Config, error) {
	_ = "STUB: not implemented"
	return *new(aws.Config), nil
}

func (p *PodIdentityCredentialProvider) getConfigWithEndpoint(ctx context.Context, endpoint string) (aws.Config, error) {
	_ = "STUB: not implemented"
	return *new(aws.Config), nil
}
