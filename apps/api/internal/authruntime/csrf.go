package authruntime

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
)

func DeriveCSRFToken(sessionToken string, csrfSecretHash string) string {
	mac := hmac.New(sha256.New, []byte(csrfSecretHash))
	mac.Write([]byte(sessionToken))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

func VerifyCSRFToken(sessionToken string, csrfSecretHash string, provided string) bool {
	expected := DeriveCSRFToken(sessionToken, csrfSecretHash)
	return hmac.Equal([]byte(expected), []byte(provided))
}
