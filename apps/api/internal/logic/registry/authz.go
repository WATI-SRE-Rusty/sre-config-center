package registry

import (
	"errors"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/wati/config-center/apps/api/internal/authruntime"
	"github.com/wati/config-center/apps/api/internal/repository"
	"github.com/wati/config-center/apps/api/internal/repository/db"
	"github.com/wati/config-center/apps/api/internal/svc"
)

var (
	ErrPermissionDenied       = errors.New("permission denied")
	ErrUnauthenticated        = errors.New("unauthenticated")
	ErrNotFound               = errors.New("not found")
	ErrSourceUnavailable      = errors.New("source unavailable")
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

func registryRepositories(svcCtx *svc.ServiceContext) (repository.RegistryRepository, repository.UserRepository, error) {
	if svcCtx == nil || svcCtx.Repositories == nil {
		return nil, nil, ErrRepositoryUnavailable
	}
	registry := svcCtx.Repositories.Registry()
	users := svcCtx.Repositories.Users()
	if registry == nil || users == nil {
		return nil, nil, ErrRepositoryUnavailable
	}
	return registry, users, nil
}

func mapRegistryError(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	return ErrRepositoryUnavailable
}

func hasScopeAccess(assignments []db.RoleAssignment, service db.Service, environment db.Environment) bool {
	for _, assignment := range assignments {
		switch assignment.ScopeType {
		case "global":
			return true
		case "service":
			if assignment.ServiceName.Valid && assignment.ServiceName.String == service.Name {
				return true
			}
		case "service_environment":
			if assignment.ServiceName.Valid && assignment.ServiceName.String == service.Name &&
				assignment.EnvironmentName.Valid && assignment.EnvironmentName.String == environment.Name {
				return true
			}
		}
	}
	return false
}
