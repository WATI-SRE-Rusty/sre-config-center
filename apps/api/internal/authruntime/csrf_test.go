package authruntime

import "testing"

func TestDeriveCSRFTokenIsDeterministic(t *testing.T) {
	sessionToken := "session-token"
	csrfSecretHash := "csrf-secret-hash"

	first := DeriveCSRFToken(sessionToken, csrfSecretHash)
	second := DeriveCSRFToken(sessionToken, csrfSecretHash)

	if first == "" {
		t.Fatalf("DeriveCSRFToken() returned empty token")
	}
	if first != second {
		t.Fatalf("DeriveCSRFToken() first = %q, second = %q", first, second)
	}
}

func TestDeriveCSRFTokenChangesWhenInputsChange(t *testing.T) {
	token := DeriveCSRFToken("session-token", "csrf-secret-hash")

	if got := DeriveCSRFToken("other-session-token", "csrf-secret-hash"); got == token {
		t.Fatalf("DeriveCSRFToken() did not change when session token changed")
	}
	if got := DeriveCSRFToken("session-token", "other-csrf-secret-hash"); got == token {
		t.Fatalf("DeriveCSRFToken() did not change when csrf secret hash changed")
	}
}

func TestVerifyCSRFTokenAcceptsOnlyExpectedToken(t *testing.T) {
	sessionToken := "session-token"
	csrfSecretHash := "csrf-secret-hash"
	expected := DeriveCSRFToken(sessionToken, csrfSecretHash)

	if !VerifyCSRFToken(sessionToken, csrfSecretHash, expected) {
		t.Fatalf("VerifyCSRFToken() rejected expected token")
	}
	if VerifyCSRFToken(sessionToken, csrfSecretHash, "wrong-token") {
		t.Fatalf("VerifyCSRFToken() accepted wrong token")
	}
	if VerifyCSRFToken("other-session-token", csrfSecretHash, expected) {
		t.Fatalf("VerifyCSRFToken() accepted token for wrong session token")
	}
	if VerifyCSRFToken(sessionToken, "other-csrf-secret-hash", expected) {
		t.Fatalf("VerifyCSRFToken() accepted token for wrong csrf secret hash")
	}
}
