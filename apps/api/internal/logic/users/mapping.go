package users

import (
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/wati/config-center/apps/api/internal/domain/policy"
	"github.com/wati/config-center/apps/api/internal/repository/db"
	"github.com/wati/config-center/apps/api/internal/types"
)

func userSummaryFromDB(user db.User) types.UserSummary {
	summary := policy.SummaryForRole(policy.Role(user.Role))
	return types.UserSummary{
		Id:           user.ID,
		Email:        user.Email,
		DisplayName:  user.DisplayName,
		AvatarUrl:    textValue(user.AvatarUrl),
		Role:         user.Role,
		Status:       user.Status,
		CreatedFrom:  user.CreatedFrom,
		FirstLoginAt: optionalTimeString(user.FirstLoginAt),
		LastLoginAt:  optionalTimeString(user.LastLoginAt),
		PermissionsSummary: types.PermissionSummary{
			CanManageUsers:        summary.CanManageUsers,
			CanDirectApply:        summary.CanDirectApply,
			CanViewSecretDirectly: summary.CanViewSecretDirectly,
			CanApproveRequests:    summary.CanApproveRequests,
		},
	}
}

func roleAssignmentInfoFromDB(role db.RoleAssignment) types.RoleAssignmentInfo {
	return types.RoleAssignmentInfo{
		Id:              role.ID,
		Role:            role.Role,
		ScopeType:       role.ScopeType,
		ServiceName:     textValue(role.ServiceName),
		EnvironmentName: textValue(role.EnvironmentName),
		GrantedBy:       textValue(role.GrantedBy),
		GrantedAt:       optionalTimeString(role.GrantedAt),
	}
}

func textValue(value pgtype.Text) string {
	if !value.Valid {
		return ""
	}
	return value.String
}

func nullableText(value string) pgtype.Text {
	if value == "" {
		return pgtype.Text{}
	}
	return pgtype.Text{String: value, Valid: true}
}

func nullableTimestamptz(value time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: value.UTC(), Valid: true}
}

func optionalTimeString(value pgtype.Timestamptz) string {
	if !value.Valid {
		return ""
	}
	return value.Time.UTC().Format(time.RFC3339)
}
