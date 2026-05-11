package requests

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	logicrequests "github.com/wati/config-center/apps/api/internal/logic/requests"
)

func TestWriteRequestsErrorMapsStableStatuses(t *testing.T) {
	tests := []struct {
		name    string
		err     error
		status  int
		code    string
		message string
	}{
		{name: "unauthenticated", err: logicrequests.ErrUnauthenticated, status: http.StatusUnauthorized, code: "unauthenticated", message: "authentication required"},
		{name: "invalid request", err: logicrequests.ErrInvalidRequest, status: http.StatusBadRequest, code: "invalid_request", message: "invalid request"},
		{name: "invalid transition", err: logicrequests.ErrInvalidStateTransition, status: http.StatusConflict, code: "invalid_state_transition", message: "invalid state transition"},
		{name: "service unavailable", err: logicrequests.ErrRepositoryUnavailable, status: http.StatusServiceUnavailable, code: "service_unavailable", message: "service unavailable"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()

			if !writeRequestsError(rec, tt.err) {
				t.Fatalf("writeRequestsError() = false, want true")
			}

			assertRequestsError(t, rec, tt.status, tt.code, tt.message)
		})
	}
}

func assertRequestsError(t *testing.T, rec *httptest.ResponseRecorder, status int, code string, message string) {
	t.Helper()
	if rec.Code != status {
		t.Fatalf("status = %d, want %d; body = %q", rec.Code, status, rec.Body.String())
	}
	var body struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode error response: %v; body = %q", err, rec.Body.String())
	}
	if body.Error.Code != code || body.Error.Message != message {
		t.Fatalf("error = %+v, want code %q message %q", body.Error, code, message)
	}
}
