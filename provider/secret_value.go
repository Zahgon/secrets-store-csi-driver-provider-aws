package provider

// Contains the actual contents of the secret fetched from either Secrete Manager
// or SSM Parameter Store along with the original descriptor.
type SecretValue struct {
	Value      []byte
	Descriptor SecretDescriptor
}

func (p *SecretValue) String() string {
	_ = "STUB: not implemented" // Do not log secrets
	return ""
}

// parse out and return specified key value pairs from the secret
func (p *SecretValue) getJsonSecrets() (s []*SecretValue, e error) {
	_ = "STUB: not implemented"
	return nil, nil
}

//fetch all specified key value pairs`
