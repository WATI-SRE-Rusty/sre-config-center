// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package secretviews

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/wati/config-center/apps/api/internal/adapter"
	"github.com/wati/config-center/apps/api/internal/authruntime"
	"github.com/wati/config-center/apps/api/internal/domain/secretview"
	"github.com/wati/config-center/apps/api/internal/observability"
	"github.com/wati/config-center/apps/api/internal/repository"
	"github.com/wati/config-center/apps/api/internal/repository/db"
	"github.com/wati/config-center/apps/api/internal/svc"
	"github.com/wati/config-center/apps/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ConsumeSecretViewLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

var (
	ErrInvalidRequest         = errors.New("invalid request")
	ErrUnauthenticated        = errors.New("unauthenticated")
	ErrPermissionDenied       = errors.New("permission denied")
	ErrNotFound               = errors.New("not found")
	ErrSecretViewExpired      = errors.New("secret view expired")
	ErrSecretViewConsumed     = errors.New("secret view consumed")
	ErrSourceUnavailable      = errors.New("source unavailable")
	ErrAuthRuntimeUnavailable = errors.New("auth runtime is unavailable")
	ErrRepositoryUnavailable  = errors.New("repository is unavailable")
)

var now = time.Now

func NowForTest(fixed time.Time) func() {
	old := now
	now = func() time.Time { return fixed }
	return func() { now = old }
}

func NewConsumeSecretViewLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ConsumeSecretViewLogic {
	return &ConsumeSecretViewLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ConsumeSecretViewLogic) ConsumeSecretView(r *http.Request, req *types.SecretViewConsumeRequest) (resp *types.SecretViewConsumeResponse, err error) {
	if req == nil || strings.TrimSpace(req.SecretViewId) == "" || strings.TrimSpace(req.Token) == "" {
		return nil, ErrInvalidRequest
	}
	actor, err := currentActor(l.svcCtx, r)
	if err != nil {
		return nil, err
	}
	registry, secretViews, audit, err := repositories(l.svcCtx)
	if err != nil {
		return nil, err
	}
	ts := now()
	grant, err := secretViews.GetApprovedSecretViewForConsume(l.ctx, db.GetApprovedSecretViewForConsumeParams{
		ID:                 req.SecretViewId,
		SingleUseTokenHash: authruntime.HashToken(req.Token),
		ExpiresAt:          nullableTimestamptz(ts),
	})
	if err != nil {
		return nil, mapConsumeLookupError(l.ctx, secretViews, req.SecretViewId, err, ts)
	}
	if grant.ViewerID != actor.UserID {
		return nil, ErrPermissionDenied
	}
	if err := secretview.CanConsume(secretview.State(grant.Status), ts, grant.ExpiresAt.Time); err != nil {
		return nil, mapSecretViewState(grant, ts)
	}
	if l.svcCtx == nil || l.svcCtx.SourceReaders == nil {
		return nil, ErrSourceUnavailable
	}
	source, err := registry.GetActiveSourceByID(l.ctx, grant.SourceID)
	if err != nil {
		return nil, mapRepositoryNotFound(err)
	}
	fragment, err := registry.GetFragmentByID(l.ctx, textValue(grant.FragmentID))
	if err != nil {
		return nil, mapRepositoryNotFound(err)
	}
	nativeRef, err := decodeObject(source.NativeRef)
	if err != nil {
		return nil, ErrSourceUnavailable
	}
	selector, err := decodeObject(fragment.Selector)
	if err != nil {
		return nil, ErrSourceUnavailable
	}
	secretRef, err := decodeObject(grant.SecretRef)
	if err != nil {
		return nil, ErrSourceUnavailable
	}
	value, err := l.svcCtx.SourceReaders.ResolveSecret(l.ctx, adapter.SourceRef{
		ID:        source.ID,
		Type:      source.SourceType,
		NativeRef: nativeRef,
	}, adapter.FragmentRef{
		ID:       fragment.ID,
		Key:      fragment.FragmentKey,
		Selector: selector,
	}, secretRef)
	if err != nil {
		return nil, ErrSourceUnavailable
	}
	consumed, err := secretViews.MarkSecretViewConsumed(l.ctx, db.MarkSecretViewConsumedParams{
		ID:         grant.ID,
		ConsumedAt: nullableTimestamptz(ts),
	})
	if err != nil {
		return nil, ErrSecretViewConsumed
	}
	if err := createAudit(l.ctx, r, audit, actor, "secret_view.consumed", map[string]any{
		"secret_view_id": grant.ID,
		"request_id":     grant.RequestID,
		"source_id":      grant.SourceID,
		"fragment_id":    textValue(grant.FragmentID),
	}); err != nil {
		return nil, ErrRepositoryUnavailable
	}
	return &types.SecretViewConsumeResponse{
		SecretViewId: consumed.ID,
		Value:        value,
		ExpiresAt:    consumed.ExpiresAt.Time.UTC().Format(time.RFC3339),
	}, nil
}

func currentActor(svcCtx *svc.ServiceContext, req *http.Request) (authruntime.Actor, error) {
	if svcCtx == nil || svcCtx.Auth == nil {
		return authruntime.Actor{}, ErrAuthRuntimeUnavailable
	}
	actor, err := svcCtx.Auth.CurrentActor(req)
	if err != nil {
		if errors.Is(err, authruntime.ErrUserSuspended) {
			return authruntime.Actor{}, ErrPermissionDenied
		}
		if errors.Is(err, pgx.ErrNoRows) || strings.Contains(err.Error(), "session cookie is required") {
			return authruntime.Actor{}, ErrUnauthenticated
		}
		return authruntime.Actor{}, err
	}
	return actor, nil
}

func repositories(svcCtx *svc.ServiceContext) (repository.RegistryRepository, repository.SecretViewRepository, repository.AuditRepository, error) {
	if svcCtx == nil || svcCtx.Repositories == nil {
		return nil, nil, nil, ErrRepositoryUnavailable
	}
	registry := svcCtx.Repositories.Registry()
	secretViews := svcCtx.Repositories.SecretViews()
	audit := svcCtx.Repositories.Audit()
	if registry == nil || secretViews == nil || audit == nil {
		return nil, nil, nil, ErrRepositoryUnavailable
	}
	return registry, secretViews, audit, nil
}

func mapConsumeLookupError(ctx context.Context, repo repository.SecretViewRepository, id string, err error, ts time.Time) error {
	if !errors.Is(err, pgx.ErrNoRows) {
		return ErrRepositoryUnavailable
	}
	grant, getErr := repo.GetSecretViewByID(ctx, id)
	if getErr != nil {
		if errors.Is(getErr, pgx.ErrNoRows) {
			return ErrNotFound
		}
		return ErrRepositoryUnavailable
	}
	return mapSecretViewState(grant, ts)
}

func mapSecretViewState(grant db.SecretView, ts time.Time) error {
	if !ts.Before(grant.ExpiresAt.Time) {
		return ErrSecretViewExpired
	}
	if grant.Status == string(secretview.StateConsumed) {
		return ErrSecretViewConsumed
	}
	return ErrNotFound
}

func mapRepositoryNotFound(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	return ErrRepositoryUnavailable
}

func createAudit(ctx context.Context, req *http.Request, repo repository.AuditRepository, actor authruntime.Actor, action string, metadata map[string]any) error {
	body, err := json.Marshal(observability.RedactMap(metadata))
	if err != nil {
		return err
	}
	_, err = repo.CreateAuditEvent(ctx, db.CreateAuditEventParams{
		ID:               "audit_" + metadata["secret_view_id"].(string),
		ActorUserID:      nullableText(actor.UserID),
		ActorEmail:       actor.Email,
		ActorRole:        nullableText(actor.Role),
		Action:           action,
		Result:           "succeeded",
		ClientIp:         nullableText(clientIP(req)),
		UserAgent:        nullableText(userAgent(req)),
		RedactedMetadata: body,
		CreatedAt:        nullableTimestamptz(now()),
	})
	return err
}

func nullableText(value string) pgtype.Text {
	value = strings.TrimSpace(value)
	if value == "" {
		return pgtype.Text{}
	}
	return pgtype.Text{String: value, Valid: true}
}

func textValue(value pgtype.Text) string {
	if !value.Valid {
		return ""
	}
	return value.String
}

func nullableTimestamptz(value time.Time) pgtype.Timestamptz {
	if value.IsZero() {
		return pgtype.Timestamptz{}
	}
	return pgtype.Timestamptz{Time: value.UTC(), Valid: true}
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

func clientIP(req *http.Request) string {
	if req == nil {
		return ""
	}
	return strings.TrimSpace(req.RemoteAddr)
}

func userAgent(req *http.Request) string {
	if req == nil {
		return ""
	}
	return req.UserAgent()
}
