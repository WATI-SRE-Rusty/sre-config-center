package identity

import (
	"fmt"
	"strings"
)

const AllowedDomain = "clare.ai"

func NormalizeEmail(email string) (string, error) {
	normalized := strings.ToLower(strings.TrimSpace(email))
	parts := strings.Split(normalized, "@")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return "", fmt.Errorf("invalid email address")
	}
	return normalized, nil
}

func IsAllowedCompanyEmail(email string) bool {
	normalized, err := NormalizeEmail(email)
	if err != nil {
		return false
	}
	return strings.HasSuffix(normalized, "@"+AllowedDomain) &&
		strings.Count(normalized, "@") == 1 &&
		strings.Split(normalized, "@")[1] == AllowedDomain
}
