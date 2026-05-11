package policy

func SummaryForRole(role Role) PermissionSummary {
	switch role {
	case RoleAdmin, RoleSRE:
		return PermissionSummary{
			CanManageUsers:        true,
			CanDirectApply:        true,
			CanViewSecretDirectly: true,
			CanApproveRequests:    true,
			CanSubmitChanges:      true,
			CanRestore:            true,
		}
	case RoleTL, RoleEM:
		return PermissionSummary{
			CanDirectApply:        true,
			CanViewSecretDirectly: true,
			CanApproveRequests:    true,
			CanSubmitChanges:      true,
		}
	case RoleQA:
		return PermissionSummary{CanSubmitChanges: true}
	default:
		return PermissionSummary{}
	}
}
