package observability

import "strings"

var sensitiveKeyParts = []string{"secret", "token", "password", "credential", "private_key", "apikey", "api_key"}

func RedactValue(key string, value string) string {
	if IsSensitiveKey(key) || looksSensitiveValue(value) {
		return "[REDACTED]"
	}
	return value
}

func RedactMap(values map[string]any) map[string]any {
	out := make(map[string]any, len(values))
	for key, value := range values {
		switch typed := value.(type) {
		case string:
			out[key] = RedactValue(key, typed)
		case map[string]any:
			out[key] = RedactMap(typed)
		default:
			if IsSensitiveKey(key) {
				out[key] = "[REDACTED]"
			} else {
				out[key] = value
			}
		}
	}
	return out
}

func ContainsSensitivePlaintext(values map[string]any) bool {
	for key, value := range values {
		switch typed := value.(type) {
		case string:
			if IsSensitiveKey(key) && typed != "" && typed != "[REDACTED]" {
				return true
			}
			if looksSensitiveValue(typed) && typed != "[REDACTED]" {
				return true
			}
		case map[string]any:
			if ContainsSensitivePlaintext(typed) {
				return true
			}
		default:
			if IsSensitiveKey(key) && value != nil {
				return true
			}
		}
	}
	return false
}

func IsSensitiveKey(key string) bool {
	key = strings.ToLower(strings.TrimSpace(key))
	for _, part := range sensitiveKeyParts {
		if strings.Contains(key, part) {
			return true
		}
	}
	return false
}

func looksSensitiveValue(value string) bool {
	value = strings.ToLower(strings.TrimSpace(value))
	return strings.HasPrefix(value, "projects/") && strings.Contains(value, "/secrets/")
}
