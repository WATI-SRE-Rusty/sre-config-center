package users

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/wati/config-center/apps/api/internal/authruntime"
	"github.com/wati/config-center/apps/api/internal/repository/db"
	"github.com/wati/config-center/apps/api/internal/svc"
	"github.com/wati/config-center/apps/api/internal/types"
)

var now = time.Now

var newID = func(prefix string) string {
	return fmt.Sprintf("%s_%d", prefix, time.Now().UnixNano())
}

func updateUserParams(req *types.UpdateUserRequest) (db.UpdateUserProfileAndStatusParams, error) {
	if req == nil || strings.TrimSpace(req.UserId) == "" {
		return db.UpdateUserProfileAndStatusParams{}, ErrInvalidRequest
	}
	if req.Status != "" && !validUserStatus(req.Status) {
		return db.UpdateUserProfileAndStatusParams{}, ErrInvalidRequest
	}
	return db.UpdateUserProfileAndStatusParams{
		ID:          req.UserId,
		UpdatedAt:   nullableTimestamptz(now()),
		DisplayName: nullableText(req.DisplayName),
		Status:      nullableText(req.Status),
	}, nil
}

func createRoleAssignmentParams(actor authruntime.Actor, userID string, role types.RoleAssignmentInput) (db.CreateRoleAssignmentParams, error) {
	userID = strings.TrimSpace(userID)
	role = normalizedRoleAssignmentInput(role)
	if strings.TrimSpace(userID) == "" || !validRole(role.Role) || !validScope(role) {
		return db.CreateRoleAssignmentParams{}, ErrInvalidRequest
	}
	return db.CreateRoleAssignmentParams{
		ID:              newID("ra"),
		UserID:          userID,
		Role:            role.Role,
		ScopeType:       role.ScopeType,
		ServiceName:     nullableText(role.ServiceName),
		EnvironmentName: nullableText(role.EnvironmentName),
		GrantedBy:       nullableText(actor.UserID),
		GrantedAt:       nullableTimestamptz(now()),
	}, nil
}

func normalizedRoleAssignmentInput(role types.RoleAssignmentInput) types.RoleAssignmentInput {
	return types.RoleAssignmentInput{
		Role:            strings.TrimSpace(role.Role),
		ScopeType:       strings.TrimSpace(role.ScopeType),
		ServiceName:     strings.TrimSpace(role.ServiceName),
		EnvironmentName: strings.TrimSpace(role.EnvironmentName),
	}
}

func validUserStatus(status string) bool {
	switch status {
	case "active", "suspended":
		return true
	default:
		return false
	}
}

func validRole(role string) bool {
	switch role {
	case "dev", "qa", "tl", "em", "sre", "admin":
		return true
	default:
		return false
	}
}

func validScope(role types.RoleAssignmentInput) bool {
	switch role.ScopeType {
	case "global":
		return strings.TrimSpace(role.ServiceName) == "" && strings.TrimSpace(role.EnvironmentName) == ""
	case "service":
		return strings.TrimSpace(role.ServiceName) != "" && strings.TrimSpace(role.EnvironmentName) == ""
	case "service_environment":
		return strings.TrimSpace(role.ServiceName) != "" && strings.TrimSpace(role.EnvironmentName) != ""
	default:
		return false
	}
}

func createAuditEvent(svcCtx *svc.ServiceContext, req *http.Request, actor authruntime.Actor, action string, metadata map[string]any) error {
	audit, err := auditRepository(svcCtx)
	if err != nil {
		return err
	}
	params, err := auditEventParams(req, actor, action, metadata)
	if err != nil {
		return err
	}
	_, err = audit.CreateAuditEvent(req.Context(), params)
	return err
}

func auditEventParams(req *http.Request, actor authruntime.Actor, action string, metadata map[string]any) (db.CreateAuditEventParams, error) {
	body, err := json.Marshal(metadata)
	if err != nil {
		return db.CreateAuditEventParams{}, err
	}
	return db.CreateAuditEventParams{
		ID:               newID("audit"),
		ActorUserID:      nullableText(actor.UserID),
		ActorEmail:       actor.Email,
		ActorRole:        nullableText(actor.Role),
		Action:           action,
		Result:           "succeeded",
		ClientIp:         nullableText(clientIP(req)),
		UserAgent:        nullableText(req.UserAgent()),
		RedactedMetadata: body,
		CreatedAt:        nullableTimestamptz(now()),
	}, nil
}

func clientIP(req *http.Request) string {
	if req == nil {
		return ""
	}
	return strings.TrimSpace(req.RemoteAddr)
}
