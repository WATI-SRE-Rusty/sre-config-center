// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package svc

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/wati/config-center/apps/api/internal/config"
	"github.com/wati/config-center/apps/api/internal/repository"
)

type ServiceContext struct {
	Config       config.Config
	DBPool       *pgxpool.Pool
	Repositories repository.Repositories
}

func NewServiceContext(c config.Config) *ServiceContext {
	ctx := &ServiceContext{
		Config: c,
	}

	if c.Database.DataSource == "" {
		return ctx
	}

	pool, err := pgxpool.New(context.Background(), c.Database.DataSource)
	if err != nil {
		panic(err)
	}

	ctx.DBPool = pool
	ctx.Repositories = repository.NewPostgresRepositories(pool)
	return ctx
}

func (s *ServiceContext) Close() {
	if s.DBPool != nil {
		s.DBPool.Close()
	}
}
