package authruntime

import (
	"net/url"
	"strings"
	"testing"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
)

func TestOIDCAuthCodeURLIncludesStateAndRedirectURL(t *testing.T) {
	provider := &GoogleOIDCProvider{
		oauth2Config: oauth2.Config{
			ClientID:     "google-client",
			ClientSecret: "google-secret",
			RedirectURL:  "https://config.example.com/auth/google/callback",
			Endpoint: oauth2.Endpoint{
				AuthURL:  "https://accounts.example.test/o/oauth2/v2/auth",
				TokenURL: "https://accounts.example.test/token",
			},
			Scopes: []string{"openid", "email", "profile"},
		},
	}

	startURL := provider.AuthCodeURL("csrf-state")
	parsed, err := url.Parse(startURL)
	if err != nil {
		t.Fatalf("parse auth url: %v", err)
	}

	query := parsed.Query()
	if got := query.Get("state"); got != "csrf-state" {
		t.Fatalf("state = %q, want csrf-state", got)
	}
	if got := query.Get("redirect_uri"); got != "https://config.example.com/auth/google/callback" {
		t.Fatalf("redirect_uri = %q, want configured redirect URL", got)
	}
}

func TestOIDCClaimsMappingProducesGoogleUser(t *testing.T) {
	user, err := googleUserFromClaims(googleIDTokenClaims{
		Email:         "admin@clare.ai",
		EmailVerified: true,
		Name:          "Clare Admin",
		Picture:       "https://profiles.example.test/admin.png",
	})
	if err != nil {
		t.Fatalf("googleUserFromClaims returned error: %v", err)
	}

	if user.Email != "admin@clare.ai" {
		t.Fatalf("Email = %q, want admin@clare.ai", user.Email)
	}
	if user.DisplayName != "Clare Admin" {
		t.Fatalf("DisplayName = %q, want Clare Admin", user.DisplayName)
	}
	if user.AvatarURL != "https://profiles.example.test/admin.png" {
		t.Fatalf("AvatarURL = %q, want profile picture", user.AvatarURL)
	}
}

func TestOIDCClaimsMappingRejectsUnverifiedEmail(t *testing.T) {
	_, err := googleUserFromClaims(googleIDTokenClaims{
		Email:         "admin@clare.ai",
		EmailVerified: false,
		Name:          "Clare Admin",
		Picture:       "https://profiles.example.test/admin.png",
	})
	if err == nil {
		t.Fatal("googleUserFromClaims returned nil error for unverified email")
	}
}

func TestOIDCCustomScopesPreserveOpenID(t *testing.T) {
	provider := &GoogleOIDCProvider{
		oauth2Config: oauth2.Config{
			ClientID:    "google-client",
			RedirectURL: "https://config.example.com/auth/google/callback",
			Endpoint: oauth2.Endpoint{
				AuthURL: "https://accounts.example.test/o/oauth2/v2/auth",
			},
			Scopes: googleOIDCScopes([]string{"email"}),
		},
	}

	startURL := provider.AuthCodeURL("csrf-state")
	parsed, err := url.Parse(startURL)
	if err != nil {
		t.Fatalf("parse auth url: %v", err)
	}

	scopes := strings.Fields(parsed.Query().Get("scope"))
	if !containsScope(scopes, oidc.ScopeOpenID) {
		t.Fatalf("scope = %q, want to contain openid", parsed.Query().Get("scope"))
	}
}

func containsScope(scopes []string, want string) bool {
	for _, scope := range scopes {
		if scope == want {
			return true
		}
	}
	return false
}
