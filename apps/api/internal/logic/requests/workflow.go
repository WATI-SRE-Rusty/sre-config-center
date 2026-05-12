package requests

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/wati/config-center/apps/api/internal/authruntime"
	policydomain "github.com/wati/config-center/apps/api/internal/domain/policy"
	"github.com/wati/config-center/apps/api/internal/domain/requeststate"
	"github.com/wati/config-center/apps/api/internal/observability"
	"github.com/wati/config-center/apps/api/internal/repository"
	"github.com/wati/config-center/apps/api/internal/repository/db"
	"github.com/wati/config-center/apps/api/internal/types"
)

func resolveScope(ctx context.Context, registry repository.RegistryRepository, serviceName string, environmentName string) (db.Service, db.Environment, error) {
	service, err := registry.GetActiveServiceByName(ctx, serviceName)
	if err != nil {
		return db.Service{}, db.Environment{}, mapRegistryError(err)
	}
	environment, err := registry.GetActiveEnvironmentByName(ctx, db.GetActiveEnvironmentByNameParams{
		ServiceID: service.ID,
		Name:      environmentName,
	})
	if err != nil {
		return db.Service{}, db.Environment{}, mapRegistryError(err)
	}
	return service, environment, nil
}

func resolveScopeByID(ctx context.Context, registry repository.RegistryRepository, serviceID string, environmentID string) (db.Service, db.Environment, error) {
	services, err := registry.ListActiveServices(ctx)
	if err != nil {
		return db.Service{}, db.Environment{}, ErrRepositoryUnavailable
	}
	for _, service := range services {
		if service.ID != serviceID {
			continue
		}
		environments, err := registry.ListActiveEnvironmentsByService(ctx, service.ID)
		if err != nil {
			return db.Service{}, db.Environment{}, ErrRepositoryUnavailable
		}
		for _, environment := range environments {
			if environment.ID == environmentID {
				return service, environment, nil
			}
		}
		return db.Service{}, db.Environment{}, ErrNotFound
	}
	return db.Service{}, db.Environment{}, ErrNotFound
}

func evaluatePolicy(actorRole policydomain.Role, action policydomain.Action, environment db.Environment, hasAccess bool, requestType string) policydomain.Output {
	return policydomain.Evaluate(policydomain.Input{
		ActorRole:       actorRole,
		Action:          action,
		Stage:           policydomain.Stage(environment.Stage),
		IsQAEnvironment: environment.IsQaEnvironment,
		HasScopeAccess:  hasAccess,
		RequestType:     domainRequestType(requestType),
	})
}

type transitionInput struct {
	requestID       string
	reason          string
	event           requeststate.Event
	stepName        string
	extraStepNames  []string
	decision        string
	requireApprover bool
	allowRequester  bool
	secretViews     repository.SecretViewRepository
}

func transitionRequest(ctx context.Context, req *http.Request, actorID string, actorEmail string, actorRole string, registry repository.RegistryRepository, users repository.UserRepository, requests repository.RequestRepository, audit repository.AuditRepository, input transitionInput) (*types.RequestResponse, error) {
	request, err := requests.GetRequestByID(ctx, input.requestID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, ErrRepositoryUnavailable
	}
	service, environment, err := resolveScopeByID(ctx, registry, request.ServiceID, request.EnvironmentID)
	if err != nil {
		return nil, err
	}
	assignments, err := users.ListActiveRoleAssignmentsForUser(ctx, actorID)
	if err != nil {
		return nil, ErrRepositoryUnavailable
	}
	selectedRole, hasAccess := selectedScopedRole(authruntime.Actor{UserID: actorID, Email: actorEmail, Role: actorRole}, assignments, service, environment)
	if !hasAccess && !(input.allowRequester && request.RequesterID == actorID) {
		return nil, ErrPermissionDenied
	}
	if input.requireApprover {
		if !input.allowRequester && request.RequesterID == actorID {
			return nil, ErrPermissionDenied
		}
		output := evaluatePolicy(selectedRole, policydomain.ActionApproveRequest, environment, hasAccess, request.Type)
		if output.Decision != policydomain.DecisionApproveOnly {
			return nil, ErrPermissionDenied
		}
	}
	next, err := requeststate.Apply(requeststate.State(request.Status), input.event)
	if err != nil {
		return nil, ErrInvalidStateTransition
	}
	ts := now()
	update := db.UpdateRequestStatusParams{ID: request.ID, Status: string(next)}
	switch input.event {
	case requeststate.EventSubmitForApproval:
		update.SubmittedAt = nullableTimestamptz(ts)
	case requeststate.EventDirectApprove:
		update.SubmittedAt = nullableTimestamptz(ts)
		update.ApprovedAt = nullableTimestamptz(ts)
	case requeststate.EventApprove:
		update.ApprovedAt = nullableTimestamptz(ts)
	}
	updated, err := requests.UpdateRequestStatus(ctx, update)
	if err != nil {
		return nil, ErrRepositoryUnavailable
	}
	if input.decision != "" {
		if _, err := requests.CreateRequestDecision(ctx, db.CreateRequestDecisionParams{
			ID:        newID("decision"),
			RequestID: request.ID,
			Decision:  input.decision,
			ActorID:   actorID,
			ActorRole: string(selectedRole),
			Reason:    input.reason,
			CreatedAt: nullableTimestamptz(ts),
		}); err != nil {
			return nil, ErrRepositoryUnavailable
		}
	}
	if err := createStep(ctx, requests, request.ID, input.stepName); err != nil {
		return nil, err
	}
	for _, stepName := range input.extraStepNames {
		if err := createStep(ctx, requests, request.ID, stepName); err != nil {
			return nil, err
		}
	}
	if err := createAudit(ctx, req, audit, actorID, actorEmail, string(selectedRole), "request."+string(input.event), map[string]any{
		"request_id": request.ID,
		"status":     string(next),
	}); err != nil {
		return nil, ErrRepositoryUnavailable
	}
	response := &types.RequestResponse{Request: mapRequest(updated)}
	if request.Type == "view_secret" && next == requeststate.StateApproved {
		grant, err := createSecretViewGrant(ctx, req, input.secretViews, audit, actorID, actorEmail, string(selectedRole), request)
		if err != nil {
			return nil, err
		}
		response.SecretView = grant
	}
	return response, nil
}

func createStep(ctx context.Context, repo repository.RequestRepository, requestID string, stepName string) error {
	if stepName == "" {
		return nil
	}
	_, err := repo.CreateRequestStep(ctx, db.CreateRequestStepParams{
		ID:        newID("step"),
		RequestID: requestID,
		StepName:  stepName,
		Status:    "succeeded",
		Metadata:  []byte(`{}`),
	})
	if err != nil {
		return ErrRepositoryUnavailable
	}
	return nil
}

func createAudit(ctx context.Context, req *http.Request, repo repository.AuditRepository, actorID string, actorEmail string, actorRole string, action string, metadata map[string]any) error {
	body, err := json.Marshal(observability.RedactMap(metadata))
	if err != nil {
		return err
	}
	_, err = repo.CreateAuditEvent(ctx, db.CreateAuditEventParams{
		ID:               newID("audit"),
		ActorUserID:      nullableText(actorID),
		ActorEmail:       actorEmail,
		ActorRole:        nullableText(actorRole),
		Action:           action,
		Result:           "succeeded",
		ClientIp:         nullableText(clientIP(req)),
		UserAgent:        nullableText(req.UserAgent()),
		RedactedMetadata: body,
		CreatedAt:        nullableTimestamptz(now()),
	})
	return err
}
