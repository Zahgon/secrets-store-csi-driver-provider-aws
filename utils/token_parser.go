package utils

const (
	// IRSAAudience is the token audience for IAM Roles for Service Accounts.
	IRSAAudience = "sts.amazonaws.com"
	// PodIdentityAudience is the token audience for EKS Pod Identity.
	PodIdentityAudience = "pods.eks.amazonaws.com"
)

type ServiceAccountToken struct {
	Token               string `json:"token"`
	ExpirationTimestamp string `json:"expirationTimestamp"`
}

// ParseServiceAccountTokens parses the CSI driver's serviceAccount.tokens JSON.
func ParseServiceAccountTokens(tokensJSON string) (map[string]ServiceAccountToken, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// GetTokenForAudience extracts a non-empty token for a specific audience from a parsed token map.
func GetTokenForAudience(tokens map[string]ServiceAccountToken, audience string) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}
