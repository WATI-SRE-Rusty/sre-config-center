package authruntime

import (
	"net/url"
	"testing"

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
	user := googleUserFromClaims(googleIDTokenClaims{
		Email:   "admin@clare.ai",
		Name:    "Clare Admin",
		Picture: "https://profiles.example.test/admin.png",
	})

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
