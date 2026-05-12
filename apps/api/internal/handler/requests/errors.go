package requests

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/wati/config-center/apps/api/internal/authruntime"
	logicrequests "github.com/wati/config-center/apps/api/internal/logic/requests"
)

type requestsErrorResponse struct {
	Error requestsErrorBody `json:"error"`
}

type requestsErrorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func writeRequestsError(w http.ResponseWriter, err error) bool {
	switch {
	case errors.Is(err, logicrequests.ErrUnauthenticated):
		writeRequestsJSONError(w, http.StatusUnauthorized, "unauthenticated", "authentication required")
		return true
	case errors.Is(err, authruntime.ErrUserSuspended):
		writeRequestsJSONError(w, http.StatusForbidden, "user_suspended", "user is suspended")
		return true
	case errors.Is(err, logicrequests.ErrPermissionDenied):
		writeRequestsJSONError(w, http.StatusForbidden, "permission_denied", "permission denied")
		return true
	case errors.Is(err, logicrequests.ErrInvalidRequest):
		writeRequestsJSONError(w, http.StatusBadRequest, "invalid_request", "invalid request")
		return true
	case errors.Is(err, logicrequests.ErrInvalidStateTransition):
		writeRequestsJSONError(w, http.StatusConflict, "invalid_state_transition", "invalid state transition")
		return true
	case errors.Is(err, logicrequests.ErrScopeLocked):
		writeRequestsJSONError(w, http.StatusConflict, "scope_locked", "scope is locked")
		return true
	case errors.Is(err, logicrequests.ErrNotFound):
		writeRequestsJSONError(w, http.StatusNotFound, "not_found", "not found")
		return true
	case errors.Is(err, logicrequests.ErrSourceUnavailable):
		writeRequestsJSONError(w, http.StatusServiceUnavailable, "source_unavailable", "source unavailable")
		return true
	case errors.Is(err, logicrequests.ErrAuthRuntimeUnavailable):
		writeRequestsJSONError(w, http.StatusServiceUnavailable, "auth_unavailable", "auth service unavailable")
		return true
	case errors.Is(err, logicrequests.ErrRepositoryUnavailable):
		writeRequestsJSONError(w, http.StatusServiceUnavailable, "service_unavailable", "service unavailable")
		return true
	default:
		return false
	}
}

func writeRequestsJSONError(w http.ResponseWriter, status int, code string, message string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(requestsErrorResponse{
		Error: requestsErrorBody{
			Code:    code,
			Message: message,
		},
	})
}
