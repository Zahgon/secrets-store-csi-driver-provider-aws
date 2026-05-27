package provider

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ssm"

	"sigs.k8s.io/secrets-store-csi-driver/provider/v1alpha1"
)

const (
	batchSize = 10 // Max parameters SSM allows in a batch.
)

// Implements the provider interface for SSM Parameter Store.
//
// Unlike the SecretsManagerProvider, this implementation is optimized to
// reduce API call rates rather than latency in order to avoid request
// throttling (which would result in higher latency).
//
// This implementation reduces API calls by batching multiple parameter requests
// together using the GetParameters call.
type ParameterStoreProvider struct {
	clients []ParameterStoreClient
}

type ParameterStoreGetter interface {
	GetParameters(ctx context.Context, params *ssm.GetParametersInput, optFns ...func(*ssm.Options)) (*ssm.GetParametersOutput, error)
}

// Parameterstore client with region
type ParameterStoreClient struct {
	IsFailover bool
	Region     string
	Client     ParameterStoreGetter
}

// Get the secret from Parameter Store.
//
// This method iterates over the requested secrets build up batches of requests
// and fetching them. As each batch is fetched, the results are saved and the
// current version map (curMap) is updated with the current version information.
func (p *ParameterStoreProvider) GetSecretValues(
	ctx context.Context,
	descriptors []*SecretDescriptor,
	curMap map[string]*v1alpha1.ObjectVersion,
) (v []*SecretValue, e error) {
	_ = "STUB: not implemented"

	// Fetch parameters in batches and build up the results in values
	return nil, nil
}

// Calculate slice end.

// Private helper function to fetch a batch secret.
//
// This method iterates over all available clients in the ParameterProvider.
// It requests a fetch from each of them.  Once a fetch succeeds it returns the
// value. If a fetch fails in all clients it returns all errors.
func (p *ParameterStoreProvider) fetchParameterStoreValue(
	ctx context.Context,
	batchDescriptors []*SecretDescriptor,
	curMap map[string]*v1alpha1.ObjectVersion,
) (values []*SecretValue, err error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Private helper function to fetch batch of secrets from a single region
//
// This method builds batch of parameters and fetches the values.
// if any parameter is failed to fetch, the parameter is returned as invalid parameter
// and the version information is updated in the current version map.
func (p *ParameterStoreProvider) fetchParameterStoreBatch(
	ctx context.Context,
	client ParameterStoreClient,
	batchDescriptors []*SecretDescriptor,
	curMap map[string]*v1alpha1.ObjectVersion,
) (v []*SecretValue, err error) {
	_ = "STUB: not implemented"
	return nil,

		// Build up the batch of parameter names.
		nil
}

// Use either version or label if specified (but not both)

// Needed for response

// Fetch the batch of secrets

// Build up the results from the batch

// SecretDescriptor key is either Name or ARN.

//Fetch individual json key value pairs if jmesPath is specified

// Update the version in the current version map.

// Factory methods to build a new ParameterStoreProvider
func NewParameterStoreProviderWithClients(clients ...ParameterStoreClient) *ParameterStoreProvider {
	_ = "STUB: not implemented"
	return nil
}

func NewParameterStoreProvider(configs []aws.Config, regions []string) *ParameterStoreProvider {
	_ = "STUB: not implemented"
	return nil
}

// Private implementation of min using ints because math.Min uses floats only.
func min(i, j int) int { _ = "STUB: not implemented"; return 0 }
