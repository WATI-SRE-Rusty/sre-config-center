package registry

import (
	"context"
	"errors"

	"github.com/wati/config-center/apps/api/internal/adapter"
	"github.com/wati/config-center/apps/api/internal/repository"
	"github.com/wati/config-center/apps/api/internal/repository/db"
)

func visibleEnvironments(ctx context.Context, registry repository.RegistryRepository, assignments []db.RoleAssignment, service db.Service, environments []db.Environment) ([]environmentWithCount, error) {
	visible := make([]environmentWithCount, 0, len(environments))
	for _, environment := range environments {
		if !hasScopeAccess(assignments, service, environment) {
			continue
		}
		sources, err := registry.ListActiveSourcesByScope(ctx, db.ListActiveSourcesByScopeParams{
			ServiceID:     service.ID,
			EnvironmentID: environment.ID,
		})
		if err != nil {
			return nil, ErrRepositoryUnavailable
		}
		visible = append(visible, environmentWithCount{environment: environment, sourceCount: int64(len(sources))})
	}
	return visible, nil
}

type environmentWithCount struct {
	environment db.Environment
	sourceCount int64
}

func mapSourceReadError(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, adapter.ErrConnectorUnavailable) || errors.Is(err, adapter.ErrReadResultNotFound) {
		return ErrSourceUnavailable
	}
	return ErrSourceUnavailable
}
