// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package svc

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/wati/config-center/apps/api/internal/adapter"
	"github.com/wati/config-center/apps/api/internal/authruntime"
	"github.com/wati/config-center/apps/api/internal/config"
	"github.com/wati/config-center/apps/api/internal/observability"
	"github.com/wati/config-center/apps/api/internal/repository"
)

type ServiceContext struct {
	Config        config.Config
	DBPool        *pgxpool.Pool
	Repositories  repository.Repositories
	Auth          *authruntime.Runtime
	SourceReaders *adapter.Registry
	Metrics       *observability.Metrics
}

func NewServiceContext(c config.Config) *ServiceContext {
	ctx := &ServiceContext{
		Config:  c,
		Metrics: observability.NewMetrics(time.Now().UTC()),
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
	ctx.Auth = newAuthRuntime(c, ctx.Repositories)
	ctx.SourceReaders = adapter.NewNativeRegistry(adapter.NativeConfig{
		Enabled: c.Adapters.Enabled,
		NFSRoot: c.Adapters.NFSRoot,
	})
	return ctx
}

func (s *ServiceContext) Ready(ctx context.Context) map[string]string {
	checks := map[string]string{"process": "ok"}
	if s == nil || s.DBPool == nil {
		checks["database"] = "skipped"
		return checks
	}
	if err := s.DBPool.Ping(ctx); err != nil {
		checks["database"] = "failed"
		return checks
	}
	checks["database"] = "ok"
	return checks
}

func (s *ServiceContext) Close() {
	if s.DBPool != nil {
		s.DBPool.Close()
	}
}

func newAuthRuntime(c config.Config, repos repository.Repositories) *authruntime.Runtime {
	if !c.Auth.Enabled || repos == nil {
		return nil
	}

	authConfig := authruntime.Config{
		Enabled:            c.Auth.Enabled,
		AllowedDomain:      c.Auth.AllowedDomain,
		SessionCookieName:  c.Auth.SessionCookieName,
		SessionTTLHours:    c.Auth.SessionTTLHours,
		CookieSecure:       c.Auth.CookieSecure,
		RedirectURL:        c.Auth.RedirectURL,
		AppRedirectURL:     c.Auth.AppRedirectURL,
		GoogleClientID:     c.Auth.GoogleClientID,
		GoogleClientSecret: c.Auth.GoogleClientSecret,
		GoogleScopes:       c.Auth.GoogleScopes,
	}
	if err := authConfig.Validate(); err != nil {
		panic(err)
	}

	provider, err := authruntime.NewGoogleOIDCProvider(context.Background(), authConfig)
	if err != nil {
		panic(err)
	}

	return &authruntime.Runtime{
		Config:   authConfig,
		Provider: provider,
		Sessions: &authruntime.SessionManager{
			Config: authConfig,
			Repo:   repos.AuthSessions(),
		},
	}
}
