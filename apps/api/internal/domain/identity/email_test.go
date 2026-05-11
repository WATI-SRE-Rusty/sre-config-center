package identity

import "testing"

func TestNormalizeEmail(t *testing.T) {
	got, err := NormalizeEmail(" Alice.Chen@CLARE.AI ")
	if err != nil {
		t.Fatalf("NormalizeEmail() error = %v", err)
	}
	if got != "alice.chen@clare.ai" {
		t.Fatalf("NormalizeEmail() = %q", got)
	}
}

func TestNormalizeEmailRejectsInvalidEmail(t *testing.T) {
	for _, input := range []string{"", "alice", "@clare.ai", "alice@", "alice@@clare.ai"} {
		t.Run(input, func(t *testing.T) {
			if got, err := NormalizeEmail(input); err == nil {
				t.Fatalf("NormalizeEmail() = %q, expected error", got)
			}
		})
	}
}

func TestIsAllowedCompanyEmail(t *testing.T) {
	allowed := []string{
		"alice@clare.ai",
		" Alice.Chen@CLARE.AI ",
	}
	for _, email := range allowed {
		if !IsAllowedCompanyEmail(email) {
			t.Fatalf("%q should be allowed", email)
		}
	}

	rejected := []string{
		"alice@example.com",
		"alice@sub.clare.ai",
		"alice@clare.ai.example.com",
		"alice",
		"@clare.ai",
	}
	for _, email := range rejected {
		if IsAllowedCompanyEmail(email) {
			t.Fatalf("%q should be rejected", email)
		}
	}
}
