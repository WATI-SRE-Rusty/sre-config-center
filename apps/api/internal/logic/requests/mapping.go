package requests

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	policydomain "github.com/wati/config-center/apps/api/internal/domain/policy"
	"github.com/wati/config-center/apps/api/internal/repository/db"
	"github.com/wati/config-center/apps/api/internal/types"
)

func mapRequest(request db.Request) types.RequestInfo {
	return types.RequestInfo{
		Id:                   request.ID,
		RequestNo:            request.RequestNo,
		Type:                 request.Type,
		Status:               request.Status,
		RequesterRole:        request.RequesterRole,
		RequiredApproverRole: textValue(request.RequiredApproverRole),
		ApprovalRule:         textValue(request.ApprovalRule),
	}
}

func nullableText(value string) pgtype.Text {
	value = strings.TrimSpace(value)
	if value == "" {
		return pgtype.Text{}
	}
	return pgtype.Text{String: value, Valid: true}
}

func nullableTimestamptz(value time.Time) pgtype.Timestamptz {
	if value.IsZero() {
		return pgtype.Timestamptz{}
	}
	return pgtype.Timestamptz{Time: value.UTC(), Valid: true}
}

func textValue(value pgtype.Text) string {
	if !value.Valid {
		return ""
	}
	return value.String
}

func jsonBytesOrDefault(value string) ([]byte, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return []byte(`{}`), nil
	}
	var decoded any
	if err := json.Unmarshal([]byte(value), &decoded); err != nil {
		return nil, ErrInvalidRequest
	}
	return []byte(value), nil
}

func decodeObject(raw []byte) (map[string]any, error) {
	if len(raw) == 0 {
		return map[string]any{}, nil
	}
	var object map[string]any
	if err := json.Unmarshal(raw, &object); err != nil {
		return nil, err
	}
	return object, nil
}

func policyActionForRequestType(requestType string) (policydomain.Action, error) {
	switch requestType {
	case "change_config":
		return policydomain.ActionEditFragment, nil
	case "view_secret":
		return policydomain.ActionRequestSecret, nil
	case "rotate_secret":
		return policydomain.ActionRotateSecret, nil
	case "restore":
		return policydomain.ActionRestore, nil
	default:
		return "", ErrInvalidRequest
	}
}

func domainRequestType(requestType string) policydomain.RequestType {
	switch requestType {
	case "view_secret":
		return policydomain.RequestTypeViewSecret
	case "rotate_secret":
		return policydomain.RequestTypeRotateSecret
	case "restore":
		return policydomain.RequestTypeRestore
	default:
		return policydomain.RequestTypeChangeConfig
	}
}

func clientIP(req *http.Request) string {
	if req == nil {
		return ""
	}
	return strings.TrimSpace(req.RemoteAddr)
}
