package db

import (
	"strings"
	"testing"
)

func TestUserSummaryQueriesUseActiveGlobalRole(t *testing.T) {
	for name, query := range map[string]string{
		"ListUsers":   listUsers,
		"GetUserByID": getUserByID,
	} {
		t.Run(name, func(t *testing.T) {
			if !strings.Contains(query, "COALESCE(active_global_role.role, users.role) AS role") {
				t.Fatalf("%s query must derive role from active global role assignment", name)
			}
			if !strings.Contains(query, "scope_type = 'global'") || !strings.Contains(query, "revoked_at IS NULL") {
				t.Fatalf("%s query must use active global role assignments", name)
			}
		})
	}
}

func TestUpdateUserProfileAndStatusReturnsActiveGlobalRole(t *testing.T) {
	if !strings.Contains(updateUserProfileAndStatus, "COALESCE((") {
		t.Fatalf("UpdateUserProfileAndStatus query must derive role from active global role assignment")
	}
	if !strings.Contains(updateUserProfileAndStatus, "scope_type = 'global'") || !strings.Contains(updateUserProfileAndStatus, "revoked_at IS NULL") {
		t.Fatalf("UpdateUserProfileAndStatus query must use active global role assignments")
	}
}
