package requests

import (
	"net/http"
	"time"

	"github.com/wati/config-center/apps/api/internal/authruntime"
	"github.com/wati/config-center/apps/api/internal/repository/db"
	"github.com/wati/config-center/apps/api/internal/types"
)

const secretViewTTL = 15 * time.Minute

var newSecretViewToken = authruntime.GenerateOpaqueToken

func buildSecretViewGrant(req *http.Request, actorID string, actorEmail string, actorRole string, request db.Request, ts time.Time) (types.SecretViewGrantInfo, db.CreateSecretViewParams, db.CreateAuditEventParams, error) {
	token, err := newSecretViewToken()
	if err != nil {
		return types.SecretViewGrantInfo{}, db.CreateSecretViewParams{}, db.CreateAuditEventParams{}, ErrRepositoryUnavailable
	}
	expiresAt := ts.Add(secretViewTTL)
	grantID := newID("secret_view")
	grantParams := db.CreateSecretViewParams{
		ID:                 grantID,
		RequestID:          request.ID,
		SourceID:           request.SourceID,
		FragmentID:         request.FragmentID,
		SecretRef:          request.RedactedPayload,
		ViewerID:           request.RequesterID,
		Status:             "approved",
		SingleUseTokenHash: authruntime.HashToken(token),
		ExpiresAt:          nullableTimestamptz(expiresAt),
		CreatedAt:          nullableTimestamptz(ts),
	}
	auditEvent, err := auditParams(req, actorID, actorEmail, actorRole, "secret_view.created", map[string]any{
		"request_id":     request.ID,
		"secret_view_id": grantID,
		"source_id":      request.SourceID,
		"fragment_id":    textValue(request.FragmentID),
	})
	if err != nil {
		return types.SecretViewGrantInfo{}, db.CreateSecretViewParams{}, db.CreateAuditEventParams{}, err
	}
	return types.SecretViewGrantInfo{
		Id:        grantID,
		Token:     token,
		ExpiresAt: expiresAt.UTC().Format(time.RFC3339),
	}, grantParams, auditEvent, nil
}
