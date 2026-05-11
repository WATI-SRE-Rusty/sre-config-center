package users

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/wati/config-center/apps/api/internal/authruntime"
	logicusers "github.com/wati/config-center/apps/api/internal/logic/users"
	"github.com/wati/config-center/apps/api/internal/repository"
)

type usersErrorResponse struct {
	Error usersErrorBody `json:"error"`
}

type usersErrorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func writeUsersError(w http.ResponseWriter, err error) bool {
	switch {
	case errors.Is(err, logicusers.ErrUnauthenticated):
		writeUsersJSONError(w, http.StatusUnauthorized, "unauthenticated", "authentication required")
		return true
	case errors.Is(err, authruntime.ErrUserSuspended):
		writeUsersJSONError(w, http.StatusForbidden, "user_suspended", "user is suspended")
		return true
	case errors.Is(err, logicusers.ErrPermissionDenied):
		writeUsersJSONError(w, http.StatusForbidden, "permission_denied", "permission denied")
		return true
	case errors.Is(err, logicusers.ErrInvalidRequest):
		writeUsersJSONError(w, http.StatusBadRequest, "invalid_request", "invalid request")
		return true
	case errors.Is(err, logicusers.ErrAuthRuntimeUnavailable):
		writeUsersJSONError(w, http.StatusServiceUnavailable, "auth_unavailable", "auth service unavailable")
		return true
	case errors.Is(err, logicusers.ErrRepositoryUnavailable), errors.Is(err, repository.ErrTransactionsUnavailable):
		writeUsersJSONError(w, http.StatusServiceUnavailable, "service_unavailable", "service unavailable")
		return true
	default:
		return false
	}
}

func writeUsersJSONError(w http.ResponseWriter, status int, code string, message string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(usersErrorResponse{
		Error: usersErrorBody{
			Code:    code,
			Message: message,
		},
	})
}
