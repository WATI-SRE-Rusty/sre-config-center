package authruntime

import (
	"net/http"
	"testing"
	"time"
)

func TestGenerateOpaqueTokenReturnsNonEmptyDifferentValues(t *testing.T) {
	first, err := GenerateOpaqueToken()
	if err != nil {
		t.Fatalf("GenerateOpaqueToken() first error = %v", err)
	}
	second, err := GenerateOpaqueToken()
	if err != nil {
		t.Fatalf("GenerateOpaqueToken() second error = %v", err)
	}

	if first == "" {
		t.Fatalf("GenerateOpaqueToken() first token is empty")
	}
	if second == "" {
		t.Fatalf("GenerateOpaqueToken() second token is empty")
	}
	if first == second {
		t.Fatalf("GenerateOpaqueToken() returned duplicate token %q", first)
	}
}

func TestHashTokenIsDeterministicAndOpaque(t *testing.T) {
	token := "session-token"

	first := HashToken(token)
	second := HashToken(token)

	if first == "" {
		t.Fatalf("HashToken() returned empty hash")
	}
	if first != second {
		t.Fatalf("HashToken() first = %q, second = %q", first, second)
	}
	if first == token {
		t.Fatalf("HashToken() returned original token")
	}
}

func TestSessionCookieSetsSecurityAttributes(t *testing.T) {
	expiresAt := time.Date(2026, 5, 11, 12, 30, 0, 0, time.UTC)

	cookie := SessionCookie("cc_session", "opaque-token", expiresAt, true)

	if cookie.Name != "cc_session" {
		t.Fatalf("SessionCookie() Name = %q", cookie.Name)
	}
	if cookie.Value != "opaque-token" {
		t.Fatalf("SessionCookie() Value = %q", cookie.Value)
	}
	if cookie.Path != "/" {
		t.Fatalf("SessionCookie() Path = %q", cookie.Path)
	}
	if !cookie.HttpOnly {
		t.Fatalf("SessionCookie() HttpOnly = false")
	}
	if !cookie.Secure {
		t.Fatalf("SessionCookie() Secure = false")
	}
	if cookie.SameSite != http.SameSiteLaxMode {
		t.Fatalf("SessionCookie() SameSite = %v", cookie.SameSite)
	}
	if !cookie.Expires.Equal(expiresAt) {
		t.Fatalf("SessionCookie() Expires = %v", cookie.Expires)
	}
}

func TestSessionCookieRespectsInsecureMode(t *testing.T) {
	cookie := SessionCookie("cc_session", "opaque-token", time.Now(), false)

	if cookie.Secure {
		t.Fatalf("SessionCookie() Secure = true")
	}
}

func TestClearSessionCookieExpiresCookie(t *testing.T) {
	cookie := ClearSessionCookie("cc_session", true)

	if cookie.Name != "cc_session" {
		t.Fatalf("ClearSessionCookie() Name = %q", cookie.Name)
	}
	if cookie.Value != "" {
		t.Fatalf("ClearSessionCookie() Value = %q", cookie.Value)
	}
	if cookie.Path != "/" {
		t.Fatalf("ClearSessionCookie() Path = %q", cookie.Path)
	}
	if !cookie.HttpOnly {
		t.Fatalf("ClearSessionCookie() HttpOnly = false")
	}
	if !cookie.Secure {
		t.Fatalf("ClearSessionCookie() Secure = false")
	}
	if cookie.SameSite != http.SameSiteLaxMode {
		t.Fatalf("ClearSessionCookie() SameSite = %v", cookie.SameSite)
	}
	if cookie.Expires.IsZero() || !cookie.Expires.Before(time.Now()) {
		t.Fatalf("ClearSessionCookie() Expires = %v, want past time", cookie.Expires)
	}
}

func TestClearSessionCookieRespectsInsecureMode(t *testing.T) {
	cookie := ClearSessionCookie("cc_session", false)

	if cookie.Secure {
		t.Fatalf("ClearSessionCookie() Secure = true")
	}
}
