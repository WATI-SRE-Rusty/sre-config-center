package authruntime

import "fmt"

type Config struct {
	Enabled            bool
	AllowedDomain      string
	SessionCookieName  string
	SessionTTLHours    int
	CookieSecure       bool
	RedirectURL        string
	AppRedirectURL     string
	GoogleClientID     string
	GoogleClientSecret string
	GoogleScopes       []string
}

func (c Config) Validate() error {
	if c.AllowedDomain == "" {
		return fmt.Errorf("allowed domain is required")
	}
	if c.SessionCookieName == "" {
		return fmt.Errorf("session cookie name is required")
	}
	if c.SessionTTLHours <= 0 {
		return fmt.Errorf("session ttl hours must be positive")
	}
	if !c.Enabled {
		return nil
	}
	if c.RedirectURL == "" || c.AppRedirectURL == "" || c.GoogleClientID == "" || c.GoogleClientSecret == "" {
		return fmt.Errorf("enabled oidc auth requires redirect url, app redirect url, client id, and client secret")
	}
	return nil
}
