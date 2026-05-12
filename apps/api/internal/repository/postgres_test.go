package repository

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/wati/config-center/apps/api/internal/repository/db"
)

func TestPostgresRepositoriesExposeBoundaries(t *testing.T) {
	repos := NewPostgresRepositoriesWithQuerier(nil)

	var _ Repositories = repos
	var _ AuthSessionRepository = repos.AuthSessions()
	var _ RegistryRepository = repos.Registry()
	var _ RequestRepository = repos.Requests()
	var _ SecretViewRepository = repos.SecretViews()
	var _ AuditRepository = repos.Audit()
	var _ VersionRepository = repos.Versions()
	var _ RestoreRepository = repos.RestoreJobs()
	var _ UserRepository = repos.Users()
}

func TestUpdateUserProfileAndStatusWithAuditRollsBackOnUpdateFailure(t *testing.T) {
	updateErr := errors.New("update failed")
	fakeDB := &fakeTxDB{tx: &fakeTx{failUpdateErr: updateErr}}
	repo := NewPostgresRepositoriesWithQuerier(fakeDB).Users()

	_, err := repo.UpdateUserProfileAndStatusWithAudit(context.Background(), updateUserWithAuditParams())

	if !errors.Is(err, updateErr) {
		t.Fatalf("UpdateUserProfileAndStatusWithAudit() error = %v, want update error", err)
	}
	assertTxOperationOrder(t, fakeDB.tx.operations, []string{
		"begin",
		"queryrow:update_user",
		"rollback",
	})
	assertNoTxOperation(t, fakeDB.tx.operations, "queryrow:create_audit_event")
	assertNoTxOperation(t, fakeDB.tx.operations, "commit")
}

func TestUpdateUserProfileAndStatusWithAuditRollsBackOnAuditFailure(t *testing.T) {
	auditErr := errors.New("audit failed")
	fakeDB := &fakeTxDB{tx: &fakeTx{failAuditErr: auditErr}}
	repo := NewPostgresRepositoriesWithQuerier(fakeDB).Users()

	_, err := repo.UpdateUserProfileAndStatusWithAudit(context.Background(), updateUserWithAuditParams())

	if !errors.Is(err, auditErr) {
		t.Fatalf("UpdateUserProfileAndStatusWithAudit() error = %v, want audit error", err)
	}
	assertTxOperationOrder(t, fakeDB.tx.operations, []string{
		"begin",
		"queryrow:update_user",
		"queryrow:create_audit_event",
		"rollback",
	})
	assertNoTxOperation(t, fakeDB.tx.operations, "commit")
}

func TestUpdateUserProfileAndStatusWithAuditCommitsAfterAuditSuccess(t *testing.T) {
	fakeDB := &fakeTxDB{tx: &fakeTx{}}
	repo := NewPostgresRepositoriesWithQuerier(fakeDB).Users()

	got, err := repo.UpdateUserProfileAndStatusWithAudit(context.Background(), updateUserWithAuditParams())

	if err != nil {
		t.Fatalf("UpdateUserProfileAndStatusWithAudit() error = %v", err)
	}
	if got.ID != "usr-target" || got.Status != "suspended" {
		t.Fatalf("updated user = %+v, want suspended target user", got)
	}
	assertTxOperationOrder(t, fakeDB.tx.operations, []string{
		"begin",
		"queryrow:update_user",
		"queryrow:create_audit_event",
		"commit",
	})
	if indexOf(fakeDB.tx.operations, "commit") < indexOf(fakeDB.tx.operations, "queryrow:create_audit_event") {
		t.Fatalf("operations = %v, commit must happen after audit success", fakeDB.tx.operations)
	}
}

func TestReplaceUserRoleAssignmentsRollsBackOnCreateFailure(t *testing.T) {
	createErr := errors.New("create failed")
	fakeDB := &fakeTxDB{tx: &fakeTx{failRoleID: "ra-fail", failRoleErr: createErr}}
	repo := NewPostgresRepositoriesWithQuerier(fakeDB).Users()

	_, err := repo.ReplaceUserRoleAssignments(context.Background(), replaceRolesParams([]db.CreateRoleAssignmentParams{
		roleParam("ra-ok"),
		roleParam("ra-fail"),
	}))

	if !errors.Is(err, createErr) {
		t.Fatalf("ReplaceUserRoleAssignments() error = %v, want create error", err)
	}
	assertTxOperationOrder(t, fakeDB.tx.operations, []string{
		"begin",
		"exec:revoke",
		"queryrow:create_role_assignment:ra-ok",
		"queryrow:create_role_assignment:ra-fail",
		"rollback",
	})
	assertNoTxOperation(t, fakeDB.tx.operations, "queryrow:create_audit_event")
	assertNoTxOperation(t, fakeDB.tx.operations, "commit")
}

func TestReplaceUserRoleAssignmentsRollsBackOnAuditFailure(t *testing.T) {
	auditErr := errors.New("audit failed")
	fakeDB := &fakeTxDB{tx: &fakeTx{failAuditErr: auditErr}}
	repo := NewPostgresRepositoriesWithQuerier(fakeDB).Users()

	_, err := repo.ReplaceUserRoleAssignments(context.Background(), replaceRolesParams([]db.CreateRoleAssignmentParams{
		roleParam("ra-ok"),
	}))

	if !errors.Is(err, auditErr) {
		t.Fatalf("ReplaceUserRoleAssignments() error = %v, want audit error", err)
	}
	assertTxOperationOrder(t, fakeDB.tx.operations, []string{
		"begin",
		"exec:revoke",
		"queryrow:create_role_assignment:ra-ok",
		"queryrow:create_audit_event",
		"rollback",
	})
	assertNoTxOperation(t, fakeDB.tx.operations, "commit")
}

func TestReplaceUserRoleAssignmentsCommitsAfterAuditSuccess(t *testing.T) {
	fakeDB := &fakeTxDB{tx: &fakeTx{}}
	repo := NewPostgresRepositoriesWithQuerier(fakeDB).Users()

	got, err := repo.ReplaceUserRoleAssignments(context.Background(), replaceRolesParams([]db.CreateRoleAssignmentParams{
		roleParam("ra-ok"),
	}))

	if err != nil {
		t.Fatalf("ReplaceUserRoleAssignments() error = %v", err)
	}
	if len(got) != 1 || got[0].ID != "ra-ok" {
		t.Fatalf("created roles = %+v, want ra-ok", got)
	}
	assertTxOperationOrder(t, fakeDB.tx.operations, []string{
		"begin",
		"exec:revoke",
		"queryrow:create_role_assignment:ra-ok",
		"queryrow:create_audit_event",
		"commit",
	})
	if indexOf(fakeDB.tx.operations, "commit") < indexOf(fakeDB.tx.operations, "queryrow:create_audit_event") {
		t.Fatalf("operations = %v, commit must happen after audit success", fakeDB.tx.operations)
	}
}

type fakeTxDB struct {
	tx *fakeTx
}

func (f *fakeTxDB) Begin(context.Context) (pgx.Tx, error) {
	f.tx.operations = append(f.tx.operations, "begin")
	return f.tx, nil
}

func (f *fakeTxDB) Exec(context.Context, string, ...interface{}) (pgconn.CommandTag, error) {
	return pgconn.CommandTag{}, nil
}

func (f *fakeTxDB) Query(context.Context, string, ...interface{}) (pgx.Rows, error) {
	return nil, errors.New("unexpected root query")
}

func (f *fakeTxDB) QueryRow(context.Context, string, ...interface{}) pgx.Row {
	return fakeRow{err: errors.New("unexpected root query row")}
}

type fakeTx struct {
	operations    []string
	failUpdateErr error
	failRoleID    string
	failRoleErr   error
	failAuditErr  error
}

func (f *fakeTx) Begin(context.Context) (pgx.Tx, error) {
	return nil, errors.New("nested transaction is not supported")
}

func (f *fakeTx) Commit(context.Context) error {
	f.operations = append(f.operations, "commit")
	return nil
}

func (f *fakeTx) Rollback(context.Context) error {
	f.operations = append(f.operations, "rollback")
	return nil
}

func (f *fakeTx) CopyFrom(context.Context, pgx.Identifier, []string, pgx.CopyFromSource) (int64, error) {
	return 0, errors.New("unexpected copy from")
}

func (f *fakeTx) SendBatch(context.Context, *pgx.Batch) pgx.BatchResults {
	return nil
}

func (f *fakeTx) LargeObjects() pgx.LargeObjects {
	return pgx.LargeObjects{}
}

func (f *fakeTx) Prepare(context.Context, string, string) (*pgconn.StatementDescription, error) {
	return nil, errors.New("unexpected prepare")
}

func (f *fakeTx) Exec(_ context.Context, query string, _ ...interface{}) (pgconn.CommandTag, error) {
	if strings.Contains(query, "UPDATE role_assignments") {
		f.operations = append(f.operations, "exec:revoke")
		return pgconn.CommandTag{}, nil
	}
	return pgconn.CommandTag{}, errors.New("unexpected exec")
}

func (f *fakeTx) Query(context.Context, string, ...interface{}) (pgx.Rows, error) {
	return nil, errors.New("unexpected query")
}

func (f *fakeTx) QueryRow(_ context.Context, query string, args ...interface{}) pgx.Row {
	switch {
	case strings.Contains(query, "UPDATE users"):
		f.operations = append(f.operations, "queryrow:update_user")
		if f.failUpdateErr != nil {
			return fakeRow{err: f.failUpdateErr}
		}
		return fakeRow{values: []any{
			args[0],
			"target@example.test",
			textValue(args[2].(pgtype.Text), "Target User"),
			pgtype.Text{},
			"dev",
			textValue(args[3].(pgtype.Text), "active"),
			"google_sso",
			pgtype.Timestamptz{},
			pgtype.Timestamptz{},
			pgtype.Timestamptz{},
			args[1],
		}}
	case strings.Contains(query, "INSERT INTO role_assignments"):
		id := args[0].(string)
		f.operations = append(f.operations, "queryrow:create_role_assignment:"+id)
		if f.failRoleErr != nil && id == f.failRoleID {
			return fakeRow{err: f.failRoleErr}
		}
		return fakeRow{values: []any{
			args[0], args[1], args[2], args[3], args[4], args[5], args[6], args[7], pgtype.Timestamptz{},
		}}
	case strings.Contains(query, "INSERT INTO audit_events"):
		f.operations = append(f.operations, "queryrow:create_audit_event")
		if f.failAuditErr != nil {
			return fakeRow{err: f.failAuditErr}
		}
		return fakeRow{values: append([]any{}, args...)}
	default:
		return fakeRow{err: errors.New("unexpected query row")}
	}
}

func (f *fakeTx) Conn() *pgx.Conn {
	return nil
}

type fakeRow struct {
	values []any
	err    error
}

func (r fakeRow) Scan(dest ...interface{}) error {
	if r.err != nil {
		return r.err
	}
	if len(dest) != len(r.values) {
		return errors.New("scan destination count mismatch")
	}
	for idx := range dest {
		reflect.ValueOf(dest[idx]).Elem().Set(reflect.ValueOf(r.values[idx]))
	}
	return nil
}

func replaceRolesParams(roles []db.CreateRoleAssignmentParams) ReplaceUserRoleAssignmentsParams {
	return ReplaceUserRoleAssignmentsParams{
		UserID:    "usr-target",
		RevokedAt: pgtype.Timestamptz{Time: time.Date(2026, 5, 11, 10, 0, 0, 0, time.UTC), Valid: true},
		Roles:     roles,
		AuditEvent: db.CreateAuditEventParams{
			ID:               "audit-001",
			ActorUserID:      pgtype.Text{String: "usr-actor", Valid: true},
			ActorEmail:       "actor@example.test",
			ActorRole:        pgtype.Text{String: "admin", Valid: true},
			Action:           "user.roles_updated",
			Result:           "succeeded",
			RedactedMetadata: []byte(`{"target_user_id":"usr-target"}`),
			CreatedAt:        pgtype.Timestamptz{Time: time.Date(2026, 5, 11, 10, 0, 0, 0, time.UTC), Valid: true},
		},
	}
}

func updateUserWithAuditParams() UpdateUserProfileAndStatusWithAuditParams {
	return UpdateUserProfileAndStatusWithAuditParams{
		Update: db.UpdateUserProfileAndStatusParams{
			ID:        "usr-target",
			UpdatedAt: pgtype.Timestamptz{Time: time.Date(2026, 5, 11, 10, 0, 0, 0, time.UTC), Valid: true},
			Status:    pgtype.Text{String: "suspended", Valid: true},
		},
		AuditEvent: db.CreateAuditEventParams{
			ID:               "audit-001",
			ActorUserID:      pgtype.Text{String: "usr-actor", Valid: true},
			ActorEmail:       "actor@example.test",
			ActorRole:        pgtype.Text{String: "admin", Valid: true},
			Action:           "user.updated",
			Result:           "succeeded",
			RedactedMetadata: []byte(`{"target_user_id":"usr-target"}`),
			CreatedAt:        pgtype.Timestamptz{Time: time.Date(2026, 5, 11, 10, 0, 0, 0, time.UTC), Valid: true},
		},
	}
}

func textValue(value pgtype.Text, fallback string) string {
	if value.Valid {
		return value.String
	}
	return fallback
}

func roleParam(id string) db.CreateRoleAssignmentParams {
	return db.CreateRoleAssignmentParams{
		ID:        id,
		UserID:    "usr-target",
		Role:      "sre",
		ScopeType: "global",
		GrantedBy: pgtype.Text{String: "usr-actor", Valid: true},
		GrantedAt: pgtype.Timestamptz{Time: time.Date(2026, 5, 11, 10, 0, 0, 0, time.UTC), Valid: true},
	}
}

func assertTxOperationOrder(t *testing.T, got []string, wantInOrder []string) {
	t.Helper()

	next := 0
	for _, op := range got {
		if next < len(wantInOrder) && op == wantInOrder[next] {
			next++
		}
	}
	if next != len(wantInOrder) {
		t.Fatalf("operations = %v, want ordered subsequence %v", got, wantInOrder)
	}
}

func assertNoTxOperation(t *testing.T, operations []string, forbidden string) {
	t.Helper()
	for _, op := range operations {
		if op == forbidden {
			t.Fatalf("operations = %v, must not contain %q", operations, forbidden)
		}
	}
}

func indexOf(operations []string, target string) int {
	for idx, op := range operations {
		if op == target {
			return idx
		}
	}
	return -1
}
