package provider

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"

	"sigs.k8s.io/secrets-store-csi-driver/provider/v1alpha1"
)

// Implements the provider interface for Secrets Manager.
//
// Unlike the ParameterStoreProvider, this implementation is optimized for
// latency and not reduced API call rates becuase Secrets Manager provides
// higher API limits.
//
// When there are no existing versions of the secret (first mount), this
// provider will just call GetSecretValue, update the current version map
// (curMap), and return the secret in the results. When there are existing
// versions (rotation reconciler case), this implementation will use the lower
// latency DescribeSecret call to first determine if the secret has been
// updated.
type SecretsManagerProvider struct {
	clients []SecretsManagerClient
}

type SecretsManagerGetDescriber interface {
	GetSecretValue(ctx context.Context, params *secretsmanager.GetSecretValueInput, optFns ...func(*secretsmanager.Options)) (*secretsmanager.GetSecretValueOutput, error)
	DescribeSecret(ctx context.Context, params *secretsmanager.DescribeSecretInput, optFns ...func(*secretsmanager.Options)) (*secretsmanager.DescribeSecretOutput, error)
}

// SecretsManager client with region
type SecretsManagerClient struct {
	Region     string
	Client     SecretsManagerGetDescriber
	IsFailover bool
}

// Get the secret from SecretsManager.
//
// This method iterates over all descriptors and requests a fetch. When
// sucessfully fetched, then it continues until all descriptors have been fetched.
// Once an error happens, it immediately returns the error.
func (p *SecretsManagerProvider) GetSecretValues(
	ctx context.Context,
	descriptors []*SecretDescriptor,
	curMap map[string]*v1alpha1.ObjectVersion,
) (v []*SecretValue, errs error) {
	_ = "STUB: not implemented"

	// Fetch each secret in order. If any secret fails we will return that secret's errors
	return nil, nil
}

// Private helper function to fetch a single secret.
//
// This method iterates over all available clients in the SecretsManagerProvider.
// It requests a fetch from each of them.  Once a fetch succeeds it returns the
//
//	value. If a fetch fails all clients it returns all errors.
func (p *SecretsManagerProvider) fetchSecretManagerValue(
	ctx context.Context,
	descriptor *SecretDescriptor,
	curMap map[string]*v1alpha1.ObjectVersion,
) (value []*SecretValue, err error) {
	_ = "STUB: not implemented"
	return nil, nil
}

//check if fatal(4XX status error) exist to error out the mount

// Private helper function to fetch a single secret from a single region
//
// This method checks if the secret is current. If a secret is not current
// (or this is the first time), the secret is fetched, added to the list of
// secrets, and the version information is updated in the current version map.
func (p *SecretsManagerProvider) fetchSecretManagerValueWithClient(
	ctx context.Context,
	client SecretsManagerClient,
	descriptor *SecretDescriptor,
	curMap map[string]*v1alpha1.ObjectVersion,
) (v []*SecretValue, e error) {
	_ = "STUB: not implemented"
	return nil,

		// Don't re-fetch if we already have the current version.
		nil
}

// If version is current, read it back in, otherwise pull it down

// Fetch the latest version.

// Build up the slice of values

//Fetch individual json key value pairs based on jmesPath

// Update the version in the current version map.

// Update the version in the current version map.

// Private helper to check if a secret is current.
//
// This method looks for the given secret in the current version map, if it
// does not exist (first time) it is not current. If the requsted secret uses
// the objectVersion parameter, the current version is compared to the required
// version to determine if it is current. Otherwise, the current vesion
// information is fetched using DescribeSecret and this method checks if the
// current version is labeled as current (AWSCURRENT) or has the label
// sepecified via objectVersionLable (if any).
func (p *SecretsManagerProvider) isCurrent(
	ctx context.Context,
	client SecretsManagerClient,
	descriptor *SecretDescriptor,
	curMap map[string]*v1alpha1.ObjectVersion,
) (cur bool, ver string, err error) {
	_ = "STUB: not implemented"

	// If we don't have this version, it is not current.
	return false, "", nil
}

// If the secret is pinned to a version see if that is what we have.

// Lookup the current version information.

// If no label is specified use current, otherwise use the specified label.

// Linear search for desired label in the list of labels on current version.

// If the current version has the desired label, it is current.

// Private helper to fetch a given secret.
//
// This method builds up the GetSecretValue request using the objectName from
// the request and any objectVersion or objectVersionLabel parameters.
func (p *SecretsManagerProvider) fetchSecret(
	ctx context.Context,
	client SecretsManagerClient,
	descriptor *SecretDescriptor,
) (ver string, val *SecretValue, err error) {
	_ = "STUB: not implemented"
	return "", nil, nil
}

// Use explicit version if specified

// Use stage label if specified

// Use either secret string or secret binary.

// Private helper to refesh a secret from its previously stored value.
//
// Reads a secret back in from the file system.
func (p *SecretsManagerProvider) reloadSecret(descriptor *SecretDescriptor) (val *SecretValue, e error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Factory methods to build a new SecretsManagerProvider
func NewSecretsManagerProviderWithClients(clients ...SecretsManagerClient) *SecretsManagerProvider {
	_ = "STUB: not implemented"
	return nil
}

func NewSecretsManagerProvider(configs []aws.Config, regions []string) *SecretsManagerProvider {
	_ = "STUB: not implemented"
	return nil
}
