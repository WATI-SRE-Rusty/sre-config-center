package authruntime

import "testing"

func TestConfigValidateRequiresOIDCFieldsWhenEnabled(t *testing.T) {
	cfg := Config{Enabled: true, AllowedDomain: "clare.ai", SessionCookieName: "cc_session", SessionTTLHours: 24}
	if err := cfg.Validate(); err == nil {
		t.Fatalf("Validate() expected error for missing OIDC fields")
	}
}

func TestConfigValidateAllowsDisabledRuntime(t *testing.T) {
	cfg := Config{Enabled: false, AllowedDomain: "clare.ai", SessionCookieName: "cc_session", SessionTTLHours: 24}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("Validate() error = %v", err)
	}
}
