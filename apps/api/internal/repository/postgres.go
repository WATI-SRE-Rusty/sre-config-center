package repository

import (
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/wati/config-center/apps/api/internal/repository/db"
)

type PostgresRepositories struct {
	authSessions AuthSessionRepository
	registry     RegistryRepository
	requests     RequestRepository
	secretViews  SecretViewRepository
	audit        AuditRepository
	versions     VersionRepository
	users        UserRepository
}

type authSessionRepository struct {
	*db.Queries
}

type registryRepository struct {
	*db.Queries
}

type requestRepository struct {
	*db.Queries
}

type secretViewRepository struct {
	*db.Queries
}

type auditRepository struct {
	*db.Queries
}

type versionRepository struct {
	*db.Queries
}

type userRepository struct {
	*db.Queries
}

func NewPostgresRepositories(pool *pgxpool.Pool) *PostgresRepositories {
	return NewPostgresRepositoriesWithQuerier(pool)
}

func NewPostgresRepositoriesWithQuerier(q db.DBTX) *PostgresRepositories {
	queries := db.New(q)

	return &PostgresRepositories{
		authSessions: authSessionRepository{Queries: queries},
		registry:     registryRepository{Queries: queries},
		requests:     requestRepository{Queries: queries},
		secretViews:  secretViewRepository{Queries: queries},
		audit:        auditRepository{Queries: queries},
		versions:     versionRepository{Queries: queries},
		users:        userRepository{Queries: queries},
	}
}

func (r *PostgresRepositories) AuthSessions() AuthSessionRepository {
	return r.authSessions
}

func (r *PostgresRepositories) Registry() RegistryRepository {
	return r.registry
}

func (r *PostgresRepositories) Requests() RequestRepository {
	return r.requests
}

func (r *PostgresRepositories) SecretViews() SecretViewRepository {
	return r.secretViews
}

func (r *PostgresRepositories) Audit() AuditRepository {
	return r.audit
}

func (r *PostgresRepositories) Versions() VersionRepository {
	return r.versions
}

func (r *PostgresRepositories) Users() UserRepository {
	return r.users
}
