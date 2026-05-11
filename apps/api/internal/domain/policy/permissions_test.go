package policy

import "testing"

func TestPermissionSummaryByRole(t *testing.T) {
	tests := []struct {
		role Role
		want PermissionSummary
	}{
		{RoleDev, PermissionSummary{}},
		{RoleQA, PermissionSummary{CanSubmitChanges: true}},
		{RoleTL, PermissionSummary{CanDirectApply: true, CanViewSecretDirectly: true, CanApproveRequests: true, CanSubmitChanges: true}},
		{RoleEM, PermissionSummary{CanDirectApply: true, CanViewSecretDirectly: true, CanApproveRequests: true, CanSubmitChanges: true}},
		{RoleSRE, PermissionSummary{CanManageUsers: true, CanDirectApply: true, CanViewSecretDirectly: true, CanApproveRequests: true, CanSubmitChanges: true, CanRestore: true}},
		{RoleAdmin, PermissionSummary{CanManageUsers: true, CanDirectApply: true, CanViewSecretDirectly: true, CanApproveRequests: true, CanSubmitChanges: true, CanRestore: true}},
	}

	for _, tt := range tests {
		t.Run(string(tt.role), func(t *testing.T) {
			got := SummaryForRole(tt.role)
			if got != tt.want {
				t.Fatalf("SummaryForRole() = %+v, want %+v", got, tt.want)
			}
		})
	}
}
