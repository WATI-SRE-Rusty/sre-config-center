package requests

import (
	"context"
	"net/http"
	"time"

	"github.com/wati/config-center/apps/api/internal/authruntime"
	"github.com/wati/config-center/apps/api/internal/repository"
	"github.com/wati/config-center/apps/api/internal/repository/db"
	"github.com/wati/config-center/apps/api/internal/types"
)

const secretViewTTL = 15 * time.Minute

var newSecretViewToken = authruntime.GenerateOpaqueToken

func createSecretViewGrant(ctx context.Context, req *http.Request, secretViews repository.SecretViewRepository, audit repository.AuditRepository, actorID string, actorEmail string, actorRole string, request db.Request) (types.SecretViewGrantInfo, error) {
	if secretViews == nil {
		return types.SecretViewGrantInfo{}, ErrRepositoryUnavailable
	}
	token, err := newSecretViewToken()
	if err != nil {
		return types.SecretViewGrantInfo{}, ErrRepositoryUnavailable
	}
	ts := now()
	expiresAt := ts.Add(secretViewTTL)
	grant, err := secretViews.CreateSecretView(ctx, db.CreateSecretViewParams{
		ID:                 newID("secret_view"),
		RequestID:          request.ID,
		SourceID:           request.SourceID,
		FragmentID:         request.FragmentID,
		SecretRef:          request.RedactedPayload,
		ViewerID:           request.RequesterID,
		Status:             "approved",
		SingleUseTokenHash: authruntime.HashToken(token),
		ExpiresAt:          nullableTimestamptz(expiresAt),
		CreatedAt:          nullableTimestamptz(ts),
	})
	if err != nil {
		return types.SecretViewGrantInfo{}, ErrRepositoryUnavailable
	}
	if err := createAudit(ctx, req, audit, actorID, actorEmail, actorRole, "secret_view.created", map[string]any{
		"request_id":     request.ID,
		"secret_view_id": grant.ID,
		"source_id":      request.SourceID,
		"fragment_id":    textValue(request.FragmentID),
	}); err != nil {
		return types.SecretViewGrantInfo{}, ErrRepositoryUnavailable
	}
	return types.SecretViewGrantInfo{
		Id:        grant.ID,
		Token:     token,
		ExpiresAt: expiresAt.UTC().Format(time.RFC3339),
	}, nil
}
