package requests

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/wati/config-center/apps/api/internal/adapter"
	"github.com/wati/config-center/apps/api/internal/domain/requeststate"
	"github.com/wati/config-center/apps/api/internal/repository"
	"github.com/wati/config-center/apps/api/internal/repository/db"
)

func transitionExecutionStatus(ctx context.Context, repo repository.RequestRepository, request db.Request, event requeststate.Event) (db.Request, error) {
	next, err := requeststate.Apply(requeststate.State(request.Status), event)
	if err != nil {
		return db.Request{}, ErrInvalidStateTransition
	}
	ts := now()
	if event == requeststate.EventStartExecution {
		updated, err := repo.StartRequestExecution(ctx, db.StartRequestExecutionParams{
			ID:         request.ID,
			ExecutedAt: nullableTimestamptz(ts),
		})
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) || isUniqueViolation(err) {
				return db.Request{}, ErrScopeLocked
			}
			return db.Request{}, ErrRepositoryUnavailable
		}
		return updated, nil
	}
	update := db.UpdateRequestStatusParams{ID: request.ID, Status: string(next)}
	switch event {
	case requeststate.EventComplete:
		update.CompletedAt = nullableTimestamptz(ts)
	}
	updated, err := repo.UpdateRequestStatus(ctx, update)
	if err != nil {
		return db.Request{}, ErrRepositoryUnavailable
	}
	return updated, nil
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

func adapterRefs(source db.Source, fragment db.Fragment) (adapter.SourceRef, adapter.FragmentRef, error) {
	nativeRef, err := decodeObject(source.NativeRef)
	if err != nil {
		return adapter.SourceRef{}, adapter.FragmentRef{}, err
	}
	selector, err := decodeObject(fragment.Selector)
	if err != nil {
		return adapter.SourceRef{}, adapter.FragmentRef{}, err
	}
	return adapter.SourceRef{
			ID:        source.ID,
			Type:      source.SourceType,
			NativeRef: nativeRef,
		}, adapter.FragmentRef{
			ID:       fragment.ID,
			Key:      fragment.FragmentKey,
			Selector: selector,
		}, nil
}
