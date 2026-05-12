package requests

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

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
	if request.Type == "view_secret" && next == requeststate.StateApproved {
		decision, steps, requestAudit, err := transitionSideEffects(req, actorID, actorEmail, string(selectedRole), request.ID, input, next, ts)
		if err != nil {
			return nil, ErrRepositoryUnavailable
		}
		grantInfo, secretView, secretViewAudit, err := buildSecretViewGrant(req, actorID, actorEmail, string(selectedRole), request, ts)
		if err != nil {
			return nil, err
		}
		updated, grant, err := requests.TransitionWithSecretViewGrant(ctx, repository.TransitionWithSecretViewGrantParams{
			Update:          update,
			Decision:        decision,
			Steps:           steps,
			RequestAudit:    requestAudit,
			SecretView:      secretView,
			SecretViewAudit: secretViewAudit,
		})
		if err != nil {
			return nil, ErrRepositoryUnavailable
		}
		grantInfo.Id = grant.ID
		return &types.RequestResponse{Request: mapRequest(updated), SecretView: grantInfo}, nil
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
	return &types.RequestResponse{Request: mapRequest(updated)}, nil
}

func createStep(ctx context.Context, repo repository.RequestRepository, requestID string, stepName string) error {
	if stepName == "" {
		return nil
	}
	_, err := repo.CreateRequestStep(ctx, requestStepParams(requestID, stepName))
	if err != nil {
		return ErrRepositoryUnavailable
	}
	return nil
}

func createAudit(ctx context.Context, req *http.Request, repo repository.AuditRepository, actorID string, actorEmail string, actorRole string, action string, metadata map[string]any) error {
	params, err := auditParams(req, actorID, actorEmail, actorRole, action, metadata)
	if err != nil {
		return err
	}
	_, err = repo.CreateAuditEvent(ctx, params)
	return err
}

func auditParams(req *http.Request, actorID string, actorEmail string, actorRole string, action string, metadata map[string]any) (db.CreateAuditEventParams, error) {
	body, err := json.Marshal(observability.RedactMap(metadata))
	if err != nil {
		return db.CreateAuditEventParams{}, err
	}
	return db.CreateAuditEventParams{
		ID:               newID("audit"),
		ActorUserID:      nullableText(actorID),
		ActorEmail:       actorEmail,
		ActorRole:        nullableText(actorRole),
		Action:           action,
		Result:           "succeeded",
		ClientIp:         nullableText(clientIP(req)),
		UserAgent:        nullableText(userAgent(req)),
		RedactedMetadata: body,
		CreatedAt:        nullableTimestamptz(now()),
	}, nil
}

func userAgent(req *http.Request) string {
	if req == nil {
		return ""
	}
	return req.UserAgent()
}

func transitionSideEffects(req *http.Request, actorID string, actorEmail string, actorRole string, requestID string, input transitionInput, next requeststate.State, ts time.Time) (*db.CreateRequestDecisionParams, []db.CreateRequestStepParams, db.CreateAuditEventParams, error) {
	var decision *db.CreateRequestDecisionParams
	if input.decision != "" {
		decision = &db.CreateRequestDecisionParams{
			ID:        newID("decision"),
			RequestID: requestID,
			Decision:  input.decision,
			ActorID:   actorID,
			ActorRole: actorRole,
			Reason:    input.reason,
			CreatedAt: nullableTimestamptz(ts),
		}
	}
	steps := make([]db.CreateRequestStepParams, 0, 1+len(input.extraStepNames))
	if input.stepName != "" {
		steps = append(steps, requestStepParams(requestID, input.stepName))
	}
	for _, stepName := range input.extraStepNames {
		if stepName != "" {
			steps = append(steps, requestStepParams(requestID, stepName))
		}
	}
	auditEvent, err := auditParams(req, actorID, actorEmail, actorRole, "request."+string(input.event), map[string]any{
		"request_id": requestID,
		"status":     string(next),
	})
	if err != nil {
		return nil, nil, db.CreateAuditEventParams{}, err
	}
	return decision, steps, auditEvent, nil
}

func requestStepParams(requestID string, stepName string) db.CreateRequestStepParams {
	return db.CreateRequestStepParams{
		ID:        newID("step"),
		RequestID: requestID,
		StepName:  stepName,
		Status:    "succeeded",
		Metadata:  []byte(`{}`),
	}
}
