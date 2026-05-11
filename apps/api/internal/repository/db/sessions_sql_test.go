package db

import (
	"strings"
	"testing"
)

func TestGetActiveSessionByHashQueryIncludesSuspendedUsers(t *testing.T) {
	if !strings.Contains(getActiveSessionByHash, "users.status") {
		t.Fatalf("GetActiveSessionByHash query must select users.status for runtime suspension checks")
	}
	if strings.Contains(getActiveSessionByHash, "users.status = 'active'") {
		t.Fatalf("GetActiveSessionByHash query filters active users before runtime suspension checks")
	}
}
