package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/wati/config-center/apps/api/internal/repository/db"
)

var ErrTransactionsUnavailable = errors.New("repository transactions unavailable")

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
	db db.DBTX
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
		users:        userRepository{Queries: queries, db: q},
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

type txBeginner interface {
	Begin(ctx context.Context) (pgx.Tx, error)
}

func (r userRepository) UpdateUserProfileAndStatusWithAudit(ctx context.Context, arg UpdateUserProfileAndStatusWithAuditParams) (db.User, error) {
	beginner, ok := r.db.(txBeginner)
	if !ok || beginner == nil {
		return db.User{}, ErrTransactionsUnavailable
	}

	tx, err := beginner.Begin(ctx)
	if err != nil {
		return db.User{}, err
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	queries := r.Queries.WithTx(tx)
	updated, err := queries.UpdateUserProfileAndStatus(ctx, arg.Update)
	if err != nil {
		return db.User{}, err
	}
	if _, err := queries.CreateAuditEvent(ctx, arg.AuditEvent); err != nil {
		return db.User{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return db.User{}, err
	}
	return updated, nil
}

func (r userRepository) ReplaceUserRoleAssignments(ctx context.Context, arg ReplaceUserRoleAssignmentsParams) ([]db.RoleAssignment, error) {
	beginner, ok := r.db.(txBeginner)
	if !ok || beginner == nil {
		return nil, ErrTransactionsUnavailable
	}

	tx, err := beginner.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	queries := r.Queries.WithTx(tx)
	if err := queries.RevokeActiveRoleAssignmentsForUser(ctx, db.RevokeActiveRoleAssignmentsForUserParams{
		UserID:    arg.UserID,
		RevokedAt: arg.RevokedAt,
	}); err != nil {
		return nil, err
	}

	created := make([]db.RoleAssignment, 0, len(arg.Roles))
	for _, role := range arg.Roles {
		inserted, err := queries.CreateRoleAssignment(ctx, role)
		if err != nil {
			return nil, err
		}
		created = append(created, inserted)
	}

	if _, err := queries.CreateAuditEvent(ctx, arg.AuditEvent); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return created, nil
}
