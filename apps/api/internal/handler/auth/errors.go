package auth

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/wati/config-center/apps/api/internal/authruntime"
	logicauth "github.com/wati/config-center/apps/api/internal/logic/auth"
)

type authErrorResponse struct {
	Error authErrorBody `json:"error"`
}

type authErrorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func writeAuthError(w http.ResponseWriter, err error) bool {
	switch {
	case errors.Is(err, logicauth.ErrUnauthenticated):
		writeAuthJSONError(w, http.StatusUnauthorized, "unauthenticated", "authentication required")
		return true
	case errors.Is(err, authruntime.ErrUserSuspended):
		writeAuthJSONError(w, http.StatusForbidden, "user_suspended", "user is suspended")
		return true
	case errors.Is(err, logicauth.ErrAuthRuntimeUnavailable):
		writeAuthJSONError(w, http.StatusServiceUnavailable, "auth_unavailable", "auth service unavailable")
		return true
	default:
		return false
	}
}

func writeAuthJSONError(w http.ResponseWriter, status int, code string, message string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(authErrorResponse{
		Error: authErrorBody{
			Code:    code,
			Message: message,
		},
	})
}
