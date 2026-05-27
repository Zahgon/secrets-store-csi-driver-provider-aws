package provider

import (
	"os"
	"regexp"
)

// An RE pattern to check for bad paths
var badPathRE = regexp.MustCompile(`(\/\.\.\/)|(^\.\.\/)|(\/\.\.$)`)

// An RE pattern to check for valid file permission
var validFilePermissionRE = regexp.MustCompile("^[0-7]{4}$")

// Default file permission
var defaultFilePermission = os.FileMode(0644)

// An individual record from the mount request indicating the secret to be
// fetched and mounted.
type SecretDescriptor struct {

	// Name of the secret
	ObjectName string `json:"objectName"`

	// Optional base file name in which to store the secret (use ObjectName if nil).
	ObjectAlias string `json:"objectAlias"`

	// Optional version id of the secret (default to latest).
	ObjectVersion string `json:"objectVersion"`

	// Optional version/stage label of the secret (defaults to latest).
	ObjectVersionLabel string `json:"objectVersionLabel"`

	// One of secretsmanager or ssmparameter (not required when using full secrets manager ARN).
	ObjectType string `json:"objectType"`

	// Optional file permission (default to driver file permission).
	FilePermission string `json:"filePermission"`

	// Optional array to specify what json key value pairs to extract from a secret and mount as individual secrets
	JMESPath []JMESPathEntry `json:"jmesPath"`

	// Optional failover object
	FailoverObject FailoverObjectEntry `json:"failoverObject"`

	// Path translation character (not part of YAML spec).
	translate string `json:"-"`

	// Mount point directory (not part of YAML spec).
	mountDir string `json:"-"`
}

// Slice of the above type used for validation in NewSecretDescriptorList
type SecretDescriptorSlice struct {
	ObjectAlias string `json:"objectAlias"`

	ObjectVersionLabel string `json:"objectVersionLabel"`
}

// An individual json key value pair to mount
type JMESPathEntry struct {
	//JMES path to use for retrieval
	Path string `json:"path"`

	//File name in which to store the secret in.
	ObjectAlias string `json:"objectAlias"`

	// Optional file permission (default to driver file permission).
	FilePermission string `json:"filePermission"`
}

// An individual json key value pair to mount
type FailoverObjectEntry struct {
	// Optional name of the failover secret
	ObjectName string `json:"objectName"`

	// Optional version id of the secret (default to latest).
	ObjectVersion string `json:"objectVersion"`

	// Optional version/stage label of the secret (defaults to latest).
	ObjectVersionLabel string `json:"objectVersionLabel"`
}

// Helper function to set the default file permission
func SetDefaultFilePermission(filePermission os.FileMode) { _ = "STUB: not implemented"; return }

// Enum of supported secret types
type SecretType int

const (
	SSMParameter SecretType = iota
	SecretsManager
)

func (sType SecretType) String() string { _ = "STUB: not implemented"; return "" }

// Private map of allowed objectType and associated ARN type. Used for
// validating and converting ARNs and objectType.
var typeMap = map[string]SecretType{
	"secretsmanager": SecretsManager,
	"ssmparameter":   SSMParameter,
	"ssm":            SSMParameter,
}

// Returns the file name where the secrets are to be written.
//
// Uses either the ObjectName or ObjectAlias to construct the file name.
func (p *SecretDescriptor) GetFileName() (path string) { _ = "STUB: not implemented"; return "" }

// Translate slashes to underscore if required.

// Strip leading slash

// Return the mount point directory
//
// Return the mount point directory pass in by the driver in the mount request.
func (p *SecretDescriptor) GetMountDir() string {
	_ = "STUB: not implemented"

	// Get the full path name (mount point + file) of the file where the seret is stored.
	//
	// Returns a path name composed of the mount point and the file name.
	return ""
}

func (p *SecretDescriptor) GetMountPath() string { _ = "STUB: not implemented"; return "" }

// Return the object type (ssmparameter, secretsmanager, or ssm)
func (p *SecretDescriptor) getObjectType() (otype string) { _ = "STUB: not implemented"; return "" }

// Other checks guarantee ARN

// Returns the secret type (ssmparameter or secretsmanager).
//
// If the ObjectType is not specified, a full ARN must be present in the
// ObjectName so this method pulls the type from the ARN when ObjectType is
// not specified.
func (p *SecretDescriptor) GetSecretType() (stype SecretType) {
	_ = "STUB: not implemented"

	// If no objectType, use ARN (but convert ssm to ssmparameter). Note that
	// SSM does not actually allow ARNs but we convert anyway for other checks.
	return *new(SecretType)
}

// Return a descriptor for a jmes object entry within the secret
func (p *SecretDescriptor) getJmesEntrySecretDescriptor(j *JMESPathEntry) (d SecretDescriptor) {
	_ = "STUB: not implemented"
	return *new(SecretDescriptor)
}

// Returns the secret name for the current descriptor.
//
// The current secret name will resolve to the ObjectName if not in failover,
//
//	and will resolve the the backup ARN if in failover.
func (p *SecretDescriptor) GetSecretName(useFailoverRegion bool) (secretName string) {
	_ = "STUB: not implemented"
	return ""
}

// Return the ObjectVersionLabel
func (p *SecretDescriptor) GetObjectVersionLabel(useFailoverRegion bool) (secretName string) {
	_ = "STUB: not implemented"
	return ""
}

// Return the ObjectVersion
func (p *SecretDescriptor) GetObjectVersion(useFailoverRegion bool) (secretName string) {
	_ = "STUB: not implemented"
	return ""
}

// Returns the secret descriptor file permission in octal
func (p *SecretDescriptor) GetFilePermission() (filePermission os.FileMode) {
	_ = "STUB: not implemented"
	return *new(os.FileMode)
}

// Private helper to validate a filePermission
//
// This function validates the filePermission and ensures it is a valid 4 digit octal string
func (p *SecretDescriptor) validateFilePermission(filePermission string) error {
	_ = "STUB: not implemented"
	// No file permission
	return nil
}

// Private helper to validate the contents of SecretDescriptor.
//
// This method is used to validate input before it is used by the rest of the
// plugin.
func (p *SecretDescriptor) validateSecretDescriptor(regions []string) error {
	_ = "STUB: not implemented"
	return nil
}

// Can only use objectVersion or objectVersionLabel for SSM not both

// Do not allow ../ in a path when translation is turned off

// Ensure the string file permission is valid octal

//ensure each jmesPath entry has a path and an objectalias

// Validate the jmesPath has a valid filePermission

// Backup arns require object alias to be set.

// Our regions must exist

// Can only use objectVersion or objectVersionLabel for SSM not both

// Private helper to validate an objectname.
//
// This function validates the objectname string, and makes sure it matches the
//
//	corresponding 'objectType' and 'region'.
func (p *SecretDescriptor) validateObjectName(objectName string, objectType string, region string) (err error) {
	_ = "STUB: not implemented"

	// Validate if ARNs
	return nil
}

// If has an ARN, validate that it matches the primary region

// Make sure either objectType is used or a full ARN is specified

// Make sure the ARN is for a supported service

// Make sure objectType is one we understand

// If both ARN and objectType are used make sure they agree

// Group requested objects by secret type and return a map (keyed by secret type) of slices of requests.
//
// This function will parse the objects array specified in the
// SecretProviderClass passed on the mount request. All entries will be
// validated. The object will be grouped into slices based on GetSecretType()
// and returned in a map keyed by secret type. This is to allow batching of
// requests.
func NewSecretDescriptorList(mountDir, translate, objectSpec string, regions []string) (
	desc map[SecretType][]*SecretDescriptor,
	e error,
) {
	_ = "STUB: not implemented"

	// See if we should substitite underscore for slash
	return nil, nil
}

// Use default

// Turn it off.

// Unpack the SecretProviderClass mount specification

// Validate each record and check for duplicates

// Group secrets of the same type together to allow batching requests

// We iterate over the descriptors, checking each one for duplicates and then adding it to the seenNames map.
// There are 4 cases in which a validation error is thrown when a descriptor with a duplicate object name is found:
// -------------------------------------------
// | # | OBJECT ALIAS | OBJECT VERSION LABEL |
// |---|--------------|----------------------|
// | 1 | duplicate    | empty                |
// | 2 | empty        | duplicate            |
// | 3 | duplicate    | duplicate            |
// | 4 | empty        | empty                |
// -------------------------------------------

// Case 1

// Case 2

// Case 3

// Case 4

// Add the descriptor to the seenNames map after validation

// Add the object alias to the seenAliases map for use in JMES path validation below

//jmesPath not used. No more checks
