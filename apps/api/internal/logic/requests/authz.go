package requests

import (
	"errors"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/wati/config-center/apps/api/internal/authruntime"
	policydomain "github.com/wati/config-center/apps/api/internal/domain/policy"
	"github.com/wati/config-center/apps/api/internal/repository"
	"github.com/wati/config-center/apps/api/internal/repository/db"
	"github.com/wati/config-center/apps/api/internal/svc"
)

var (
	ErrPermissionDenied       = errors.New("permission denied")
	ErrInvalidRequest         = errors.New("invalid request")
	ErrInvalidStateTransition = errors.New("invalid state transition")
	ErrScopeLocked            = errors.New("scope locked")
	ErrSourceUnavailable      = errors.New("source unavailable")
	ErrUnauthenticated        = errors.New("unauthenticated")
	ErrNotFound               = errors.New("not found")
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

func requestRepositories(svcCtx *svc.ServiceContext) (repository.RegistryRepository, repository.UserRepository, repository.RequestRepository, repository.AuditRepository, error) {
	if svcCtx == nil || svcCtx.Repositories == nil {
		return nil, nil, nil, nil, ErrRepositoryUnavailable
	}
	registry := svcCtx.Repositories.Registry()
	users := svcCtx.Repositories.Users()
	requests := svcCtx.Repositories.Requests()
	audit := svcCtx.Repositories.Audit()
	if registry == nil || users == nil || requests == nil || audit == nil {
		return nil, nil, nil, nil, ErrRepositoryUnavailable
	}
	return registry, users, requests, audit, nil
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

func selectedScopedRole(actor authruntime.Actor, assignments []db.RoleAssignment, service db.Service, environment db.Environment) (policydomain.Role, bool) {
	type match struct {
		role        policydomain.Role
		specificity int
	}
	best := match{}
	for _, assignment := range assignments {
		specificity, ok := assignmentSpecificity(assignment, service, environment)
		if !ok || specificity <= best.specificity {
			continue
		}
		best = match{role: policydomain.Role(assignment.Role), specificity: specificity}
	}
	if best.specificity > 0 {
		return best.role, true
	}
	if actor.Role != "" {
		return policydomain.Role(actor.Role), false
	}
	return policydomain.RoleDev, false
}

func assignmentSpecificity(assignment db.RoleAssignment, service db.Service, environment db.Environment) (int, bool) {
	switch assignment.ScopeType {
	case "global":
		return 1, true
	case "service":
		return 2, assignment.ServiceName.Valid && assignment.ServiceName.String == service.Name
	case "service_environment":
		return 3, assignment.ServiceName.Valid && assignment.ServiceName.String == service.Name &&
			assignment.EnvironmentName.Valid && assignment.EnvironmentName.String == environment.Name
	default:
		return 0, false
	}
}
