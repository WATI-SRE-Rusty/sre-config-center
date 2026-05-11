package users

import (
	"errors"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/wati/config-center/apps/api/internal/authruntime"
	"github.com/wati/config-center/apps/api/internal/domain/policy"
	"github.com/wati/config-center/apps/api/internal/repository"
	"github.com/wati/config-center/apps/api/internal/svc"
)

var (
	ErrPermissionDenied       = errors.New("permission denied")
	ErrInvalidRequest         = errors.New("invalid request")
	ErrUnauthenticated        = errors.New("unauthenticated")
	ErrAuthRuntimeUnavailable = errors.New("auth runtime is unavailable")
	ErrRepositoryUnavailable  = errors.New("repository is unavailable")
)

func currentActor(svcCtx *svc.ServiceContext, req *http.Request) (authruntime.Actor, error) {
	if svcCtx == nil || svcCtx.Auth == nil {
		return authruntime.Actor{}, ErrAuthRuntimeUnavailable
	}
	actor, err := svcCtx.Auth.CurrentActor(req)
	if err != nil {
		return authruntime.Actor{}, mapSessionError(err)
	}
	return actor, nil
}

func requireManageUsers(actor authruntime.Actor) error {
	out := policy.Evaluate(policy.Input{
		ActorRole:      policy.Role(actor.Role),
		Action:         policy.ActionManageUsers,
		HasScopeAccess: true,
	})
	if out.Decision != policy.DecisionAllowed {
		return ErrPermissionDenied
	}
	return nil
}

func mapSessionError(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, authruntime.ErrUserSuspended) {
		return err
	}
	if errors.Is(err, pgx.ErrNoRows) || strings.Contains(err.Error(), "session cookie is required") {
		return ErrUnauthenticated
	}
	return err
}

func usersRepository(svcCtx *svc.ServiceContext) (repository.UserRepository, error) {
	if svcCtx == nil || svcCtx.Repositories == nil || svcCtx.Repositories.Users() == nil {
		return nil, ErrRepositoryUnavailable
	}
	return svcCtx.Repositories.Users(), nil
}

func auditRepository(svcCtx *svc.ServiceContext) (repository.AuditRepository, error) {
	if svcCtx == nil || svcCtx.Repositories == nil || svcCtx.Repositories.Audit() == nil {
		return nil, ErrRepositoryUnavailable
	}
	return svcCtx.Repositories.Audit(), nil
}
