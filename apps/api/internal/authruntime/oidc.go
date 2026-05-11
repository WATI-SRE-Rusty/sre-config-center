package authruntime

import (
	"context"
	"fmt"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
)

type OIDCProvider interface {
	AuthCodeURL(state string) string
	ExchangeAndVerify(ctx context.Context, code string) (GoogleUser, error)
}

type GoogleOIDCProvider struct {
	oauth2Config oauth2.Config
	verifier     *oidc.IDTokenVerifier
}

type googleIDTokenClaims struct {
	Email         string `json:"email"`
	EmailVerified bool   `json:"email_verified"`
	Name          string `json:"name"`
	Picture       string `json:"picture"`
}

func NewGoogleOIDCProvider(ctx context.Context, cfg Config) (*GoogleOIDCProvider, error) {
	provider, err := oidc.NewProvider(ctx, "https://accounts.google.com")
	if err != nil {
		return nil, err
	}

	return &GoogleOIDCProvider{
		oauth2Config: oauth2.Config{
			ClientID:     cfg.GoogleClientID,
			ClientSecret: cfg.GoogleClientSecret,
			RedirectURL:  cfg.RedirectURL,
			Endpoint:     provider.Endpoint(),
			Scopes:       googleOIDCScopes(cfg.GoogleScopes),
		},
		verifier: provider.Verifier(&oidc.Config{ClientID: cfg.GoogleClientID}),
	}, nil
}

func (p *GoogleOIDCProvider) AuthCodeURL(state string) string {
	return p.oauth2Config.AuthCodeURL(state)
}

func (p *GoogleOIDCProvider) ExchangeAndVerify(ctx context.Context, code string) (GoogleUser, error) {
	token, err := p.oauth2Config.Exchange(ctx, code)
	if err != nil {
		return GoogleUser{}, err
	}

	rawIDToken, ok := token.Extra("id_token").(string)
	if !ok || rawIDToken == "" {
		return GoogleUser{}, fmt.Errorf("oidc token response missing id_token")
	}

	idToken, err := p.verifier.Verify(ctx, rawIDToken)
	if err != nil {
		return GoogleUser{}, err
	}

	var claims googleIDTokenClaims
	if err := idToken.Claims(&claims); err != nil {
		return GoogleUser{}, err
	}

	return googleUserFromClaims(claims)
}

func googleUserFromClaims(claims googleIDTokenClaims) (GoogleUser, error) {
	if !claims.EmailVerified {
		return GoogleUser{}, fmt.Errorf("google email is not verified")
	}
	return GoogleUser{
		Email:       claims.Email,
		DisplayName: claims.Name,
		AvatarURL:   claims.Picture,
	}, nil
}

func googleOIDCScopes(configuredScopes []string) []string {
	if len(configuredScopes) == 0 {
		return []string{oidc.ScopeOpenID, "email", "profile"}
	}

	scopes := make([]string, 0, len(configuredScopes)+1)
	hasOpenID := false
	for _, scope := range configuredScopes {
		if scope == oidc.ScopeOpenID {
			hasOpenID = true
		}
		scopes = append(scopes, scope)
	}
	if !hasOpenID {
		scopes = append([]string{oidc.ScopeOpenID}, scopes...)
	}
	return scopes
}
