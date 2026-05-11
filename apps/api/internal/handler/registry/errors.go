package registry

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/wati/config-center/apps/api/internal/authruntime"
	logicregistry "github.com/wati/config-center/apps/api/internal/logic/registry"
)

type registryErrorResponse struct {
	Error registryErrorBody `json:"error"`
}

type registryErrorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func writeRegistryError(w http.ResponseWriter, err error) bool {
	switch {
	case errors.Is(err, logicregistry.ErrUnauthenticated):
		writeRegistryJSONError(w, http.StatusUnauthorized, "unauthenticated", "authentication required")
		return true
	case errors.Is(err, authruntime.ErrUserSuspended):
		writeRegistryJSONError(w, http.StatusForbidden, "user_suspended", "user is suspended")
		return true
	case errors.Is(err, logicregistry.ErrPermissionDenied):
		writeRegistryJSONError(w, http.StatusForbidden, "permission_denied", "permission denied")
		return true
	case errors.Is(err, logicregistry.ErrNotFound):
		writeRegistryJSONError(w, http.StatusNotFound, "not_found", "not found")
		return true
	case errors.Is(err, logicregistry.ErrSourceUnavailable):
		writeRegistryJSONError(w, http.StatusServiceUnavailable, "source_unavailable", "source unavailable")
		return true
	case errors.Is(err, logicregistry.ErrAuthRuntimeUnavailable):
		writeRegistryJSONError(w, http.StatusServiceUnavailable, "auth_unavailable", "auth service unavailable")
		return true
	case errors.Is(err, logicregistry.ErrRepositoryUnavailable):
		writeRegistryJSONError(w, http.StatusServiceUnavailable, "service_unavailable", "service unavailable")
		return true
	default:
		return false
	}
}

func writeRegistryJSONError(w http.ResponseWriter, status int, code string, message string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(registryErrorResponse{
		Error: registryErrorBody{
			Code:    code,
			Message: message,
		},
	})
}
