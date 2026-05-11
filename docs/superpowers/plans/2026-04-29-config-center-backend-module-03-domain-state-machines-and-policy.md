# Config Center Backend Module 03 Domain State Machines And Policy Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Implement pure Go domain packages for Config Center request lifecycle, secret-view lifecycle, company email validation, and built-in role/scope policy decisions.

**Architecture:** Domain code lives under `apps/api/internal/domain` and remains independent from go-zero handlers, PostgreSQL repositories, sqlc generated models, and source adapters. State machines expose small typed transition functions; policy evaluation accepts a plain input struct and returns a decision struct compatible with the Module 01 API contract. Later modules will call these packages from auth, policy, request, and secret-view logic.

**Tech Stack:** Go 1.24.0, Go `testing`, table-driven tests, no new runtime dependencies.

---

## Source Context

Read before implementation:

- `docs/superpowers/specs/2026-04-29-config-center-backend-implementation-spec-design.md`
- `docs/superpowers/plans/2026-04-29-config-center-backend-module-roadmap.md`
- `docs/superpowers/plans/2026-04-29-config-center-backend-module-02-database-schema-and-repository-foundation.md`
- `docs/tech-design.md`
- `apps/api/api/configcenter.api`

## Scope

In scope:

- Pure Go request state machine.
- Pure Go secret-view state machine.
- Pure Go session/email identity rules for `@clare.ai`.
- Pure Go built-in policy evaluator for read, edit, direct apply, approve, view secret, rotate secret, and restore decisions.
- Tests proving invalid transitions, `finalize_failed` semantics, single-use secret views, company email validation, and built-in approval rules.

Out of scope:

- Persisting state transitions to PostgreSQL.
- Calling sqlc repositories from domain code.
- Google OIDC runtime.
- CSRF/session cookie runtime.
- Request create/submit/approve/reject handler behavior.
- Source adapters and connector validation.
- Secret plaintext resolution or consume endpoint implementation.

## File Structure

Create:

```text
apps/api/internal/domain/requeststate/state.go
apps/api/internal/domain/requeststate/state_test.go
apps/api/internal/domain/secretview/state.go
apps/api/internal/domain/secretview/state_test.go
apps/api/internal/domain/identity/email.go
apps/api/internal/domain/identity/email_test.go
apps/api/internal/domain/policy/types.go
apps/api/internal/domain/policy/evaluator.go
apps/api/internal/domain/policy/evaluator_test.go
apps/api/internal/domain/policy/permissions.go
apps/api/internal/domain/policy/permissions_test.go
```

Modify:

```text
apps/api/internal/logic/policy/evaluatepolicylogic.go
```

Do not modify:

```text
apps/api/internal/repository/**
apps/api/migrations/**
apps/api/queries/**
apps/api/internal/handler/**
```

## Domain Design

Request package:

- Defines typed `State` constants matching spec values.
- Defines typed `Event` constants representing domain transition causes.
- Exposes `Apply(current State, event Event) (State, error)`.
- Exposes `CanTransition(from State, to State) bool`.
- Exposes `IsTerminal(state State) bool`.
- Exposes `RequiresOperatorResolution(state State) bool`.
- Treats `completed`, `rejected`, `expired`, and `cancelled` as terminal.
- Treats `finalize_failed` as requiring operator resolution and not as a normal terminal success/failure.

Secret-view package:

- Defines typed `State` constants matching spec values.
- Exposes `Apply(current State, event Event) (State, error)`.
- Exposes `CanConsume(state State, now time.Time, expiresAt time.Time) error`.
- Exposes `IsTerminal(state State) bool`.
- Allows consume only from `approved` before expiration.

Identity package:

- Exposes `NormalizeEmail(email string) (string, error)`.
- Exposes `IsAllowedCompanyEmail(email string) bool`.
- Accepts only lowercase-normalized `@clare.ai` addresses.
- Rejects empty local parts, non-email strings, subdomains like `alice@sub.clare.ai`, and other domains.

Policy package:

- Defines role, environment stage, action, request type, source type, decision, and approval rule constants.
- Exposes `Evaluate(input Input) Output`.
- Exposes permission summary helpers used by later auth/session module.
- Does not load role assignments from the database; input already contains the effective role and scope flags.

## Task 1: Baseline And Branch Hygiene

**Files:**

- No source changes

- [ ] **Step 1: Confirm branch and dirty worktree**

Run:

```bash
git status --short --branch
```

Expected: branch is `codex/config-center-backend-module-03`. Existing user docs/prototype/screenshot changes may be present and must not be staged or reverted.

- [ ] **Step 2: Verify backend baseline**

Run:

```bash
npm run test:api
cd apps/api && goctl api validate --api api/configcenter.api && go test ./...
```

Expected: all commands pass before domain changes.

## Task 2: Request State Machine

**Files:**

- Create: `apps/api/internal/domain/requeststate/state.go`
- Create: `apps/api/internal/domain/requeststate/state_test.go`

- [ ] **Step 1: Write failing request state tests**

Create `apps/api/internal/domain/requeststate/state_test.go`:

```go
package requeststate

import "testing"

func TestApplyValidTransitions(t *testing.T) {
	tests := []struct {
		name    string
		current State
		event   Event
		want    State
	}{
		{"submit for approval", StateDraft, EventSubmitForApproval, StatePendingApproval},
		{"direct approve draft", StateDraft, EventDirectApprove, StateApproved},
		{"approve pending", StatePendingApproval, EventApprove, StateApproved},
		{"reject pending", StatePendingApproval, EventReject, StateRejected},
		{"expire pending", StatePendingApproval, EventExpire, StateExpired},
		{"start execution", StateApproved, EventStartExecution, StateExecuting},
		{"complete execution", StateExecuting, EventComplete, StateCompleted},
		{"conflict execution", StateExecuting, EventConflict, StateConflicted},
		{"fail execution", StateExecuting, EventFail, StateFailed},
		{"finalize fail execution", StateExecuting, EventFinalizeFail, StateFinalizeFailed},
		{"reload conflict draft", StateConflicted, EventReloadDraft, StateDraft},
		{"retry failed draft", StateFailed, EventPrepareRetry, StateDraft},
		{"cancel draft", StateDraft, EventCancel, StateCancelled},
		{"cancel pending", StatePendingApproval, EventCancel, StateCancelled},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Apply(tt.current, tt.event)
			if err != nil {
				t.Fatalf("Apply() error = %v", err)
			}
			if got != tt.want {
				t.Fatalf("Apply() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestApplyRejectsInvalidTransitions(t *testing.T) {
	tests := []struct {
		name    string
		current State
		event   Event
	}{
		{"completed cannot return to draft", StateCompleted, EventReloadDraft},
		{"rejected cannot approve", StateRejected, EventApprove},
		{"expired cannot start execution", StateExpired, EventStartExecution},
		{"cancelled cannot submit", StateCancelled, EventSubmitForApproval},
		{"finalize failed cannot complete normally", StateFinalizeFailed, EventComplete},
		{"draft cannot complete", StateDraft, EventComplete},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got, err := Apply(tt.current, tt.event); err == nil {
				t.Fatalf("Apply() = %q, expected error", got)
			}
		})
	}
}

func TestTerminalAndOperatorResolutionSemantics(t *testing.T) {
	for _, state := range []State{StateCompleted, StateRejected, StateExpired, StateCancelled} {
		if !IsTerminal(state) {
			t.Fatalf("%q should be terminal", state)
		}
		if RequiresOperatorResolution(state) {
			t.Fatalf("%q should not require operator resolution", state)
		}
	}

	if IsTerminal(StateFinalizeFailed) {
		t.Fatalf("finalize_failed must not be a normal terminal state")
	}
	if !RequiresOperatorResolution(StateFinalizeFailed) {
		t.Fatalf("finalize_failed must require operator resolution")
	}
}
```

- [ ] **Step 2: Run request state tests and verify failure**

Run:

```bash
cd apps/api
go test ./internal/domain/requeststate -count=1
```

Expected: fail because the package does not exist or exported symbols are undefined.

- [ ] **Step 3: Implement request state machine**

Create `apps/api/internal/domain/requeststate/state.go`:

```go
package requeststate

import "fmt"

type State string

const (
	StateDraft           State = "draft"
	StatePendingApproval State = "pending_approval"
	StateApproved        State = "approved"
	StateExecuting       State = "executing"
	StateConflicted      State = "conflicted"
	StateFailed          State = "failed"
	StateCompleted       State = "completed"
	StateFinalizeFailed  State = "finalize_failed"
	StateCancelled       State = "cancelled"
	StateRejected        State = "rejected"
	StateExpired         State = "expired"
)

type Event string

const (
	EventSubmitForApproval Event = "submit_for_approval"
	EventDirectApprove     Event = "direct_approve"
	EventApprove           Event = "approve"
	EventReject            Event = "reject"
	EventExpire            Event = "expire"
	EventStartExecution    Event = "start_execution"
	EventComplete          Event = "complete"
	EventConflict          Event = "conflict"
	EventFail              Event = "fail"
	EventFinalizeFail      Event = "finalize_fail"
	EventReloadDraft       Event = "reload_draft"
	EventPrepareRetry      Event = "prepare_retry"
	EventCancel            Event = "cancel"
)

var transitions = map[State]map[Event]State{
	StateDraft: {
		EventSubmitForApproval: StatePendingApproval,
		EventDirectApprove:     StateApproved,
		EventCancel:            StateCancelled,
	},
	StatePendingApproval: {
		EventApprove: StateApproved,
		EventReject:  StateRejected,
		EventExpire:  StateExpired,
		EventCancel:  StateCancelled,
	},
	StateApproved: {
		EventStartExecution: StateExecuting,
	},
	StateExecuting: {
		EventComplete:     StateCompleted,
		EventConflict:     StateConflicted,
		EventFail:         StateFailed,
		EventFinalizeFail: StateFinalizeFailed,
	},
	StateConflicted: {
		EventReloadDraft: StateDraft,
	},
	StateFailed: {
		EventPrepareRetry: StateDraft,
	},
}

func Apply(current State, event Event) (State, error) {
	next, ok := transitions[current][event]
	if !ok {
		return "", fmt.Errorf("invalid request transition: %s via %s", current, event)
	}
	return next, nil
}

func CanTransition(from State, to State) bool {
	for _, next := range transitions[from] {
		if next == to {
			return true
		}
	}
	return false
}

func IsTerminal(state State) bool {
	switch state {
	case StateCompleted, StateRejected, StateExpired, StateCancelled:
		return true
	default:
		return false
	}
}

func RequiresOperatorResolution(state State) bool {
	return state == StateFinalizeFailed
}
```

- [ ] **Step 4: Run request state tests and verify pass**

Run:

```bash
cd apps/api
go test ./internal/domain/requeststate -count=1
```

Expected: pass.

- [ ] **Step 5: Commit request state machine**

Run:

```bash
git add apps/api/internal/domain/requeststate
git commit -m "feat: add request state domain"
```

Expected: commit includes only requeststate files.

## Task 3: Secret View State Machine

**Files:**

- Create: `apps/api/internal/domain/secretview/state.go`
- Create: `apps/api/internal/domain/secretview/state_test.go`

- [ ] **Step 1: Write failing secret-view tests**

Create `apps/api/internal/domain/secretview/state_test.go`:

```go
package secretview

import (
	"testing"
	"time"
)

func TestApplyValidTransitions(t *testing.T) {
	tests := []struct {
		name    string
		current State
		event   Event
		want    State
	}{
		{"approve created", StateCreated, EventApprove, StateApproved},
		{"consume approved", StateApproved, EventConsume, StateConsumed},
		{"expire approved", StateApproved, EventExpire, StateExpired},
		{"revoke approved", StateApproved, EventRevoke, StateRevoked},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Apply(tt.current, tt.event)
			if err != nil {
				t.Fatalf("Apply() error = %v", err)
			}
			if got != tt.want {
				t.Fatalf("Apply() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestApplyRejectsReplayAndInvalidTransitions(t *testing.T) {
	tests := []struct {
		name    string
		current State
		event   Event
	}{
		{"created cannot consume", StateCreated, EventConsume},
		{"consumed cannot consume again", StateConsumed, EventConsume},
		{"expired cannot consume", StateExpired, EventConsume},
		{"revoked cannot approve", StateRevoked, EventApprove},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got, err := Apply(tt.current, tt.event); err == nil {
				t.Fatalf("Apply() = %q, expected error", got)
			}
		})
	}
}

func TestCanConsume(t *testing.T) {
	now := time.Date(2026, 5, 8, 10, 0, 0, 0, time.UTC)
	expiresAt := now.Add(time.Minute)

	if err := CanConsume(StateApproved, now, expiresAt); err != nil {
		t.Fatalf("approved unexpired view should consume: %v", err)
	}
	if err := CanConsume(StateConsumed, now, expiresAt); err == nil {
		t.Fatalf("consumed view should not consume again")
	}
	if err := CanConsume(StateApproved, expiresAt, expiresAt); err == nil {
		t.Fatalf("expired view should not consume")
	}
}

func TestTerminalStates(t *testing.T) {
	for _, state := range []State{StateConsumed, StateExpired, StateRevoked} {
		if !IsTerminal(state) {
			t.Fatalf("%q should be terminal", state)
		}
	}
	if IsTerminal(StateApproved) {
		t.Fatalf("approved should not be terminal")
	}
}
```

- [ ] **Step 2: Run secret-view tests and verify failure**

Run:

```bash
cd apps/api
go test ./internal/domain/secretview -count=1
```

Expected: fail because the package does not exist or exported symbols are undefined.

- [ ] **Step 3: Implement secret-view state machine**

Create `apps/api/internal/domain/secretview/state.go`:

```go
package secretview

import (
	"fmt"
	"time"
)

type State string

const (
	StateCreated  State = "created"
	StateApproved State = "approved"
	StateConsumed State = "consumed"
	StateExpired  State = "expired"
	StateRevoked  State = "revoked"
)

type Event string

const (
	EventApprove Event = "approve"
	EventConsume Event = "consume"
	EventExpire  Event = "expire"
	EventRevoke  Event = "revoke"
)

var transitions = map[State]map[Event]State{
	StateCreated: {
		EventApprove: StateApproved,
	},
	StateApproved: {
		EventConsume: StateConsumed,
		EventExpire:  StateExpired,
		EventRevoke:  StateRevoked,
	},
}

func Apply(current State, event Event) (State, error) {
	next, ok := transitions[current][event]
	if !ok {
		return "", fmt.Errorf("invalid secret view transition: %s via %s", current, event)
	}
	return next, nil
}

func CanConsume(state State, now time.Time, expiresAt time.Time) error {
	if state != StateApproved {
		return fmt.Errorf("secret view is not approved: %s", state)
	}
	if !now.Before(expiresAt) {
		return fmt.Errorf("secret view expired at %s", expiresAt.UTC().Format(time.RFC3339))
	}
	return nil
}

func IsTerminal(state State) bool {
	switch state {
	case StateConsumed, StateExpired, StateRevoked:
		return true
	default:
		return false
	}
}
```

- [ ] **Step 4: Run secret-view tests and verify pass**

Run:

```bash
cd apps/api
go test ./internal/domain/secretview -count=1
```

Expected: pass.

- [ ] **Step 5: Commit secret-view state machine**

Run:

```bash
git add apps/api/internal/domain/secretview
git commit -m "feat: add secret view state domain"
```

Expected: commit includes only secretview files.

## Task 4: Company Email Rules

**Files:**

- Create: `apps/api/internal/domain/identity/email.go`
- Create: `apps/api/internal/domain/identity/email_test.go`

- [ ] **Step 1: Write failing email tests**

Create `apps/api/internal/domain/identity/email_test.go`:

```go
package identity

import "testing"

func TestNormalizeEmail(t *testing.T) {
	got, err := NormalizeEmail(" Alice.Chen@CLARE.AI ")
	if err != nil {
		t.Fatalf("NormalizeEmail() error = %v", err)
	}
	if got != "alice.chen@clare.ai" {
		t.Fatalf("NormalizeEmail() = %q", got)
	}
}

func TestNormalizeEmailRejectsInvalidEmail(t *testing.T) {
	for _, input := range []string{"", "alice", "@clare.ai", "alice@", "alice@@clare.ai"} {
		t.Run(input, func(t *testing.T) {
			if got, err := NormalizeEmail(input); err == nil {
				t.Fatalf("NormalizeEmail() = %q, expected error", got)
			}
		})
	}
}

func TestIsAllowedCompanyEmail(t *testing.T) {
	allowed := []string{
		"alice@clare.ai",
		" Alice.Chen@CLARE.AI ",
	}
	for _, email := range allowed {
		if !IsAllowedCompanyEmail(email) {
			t.Fatalf("%q should be allowed", email)
		}
	}

	rejected := []string{
		"alice@example.com",
		"alice@sub.clare.ai",
		"alice@clare.ai.example.com",
		"alice",
		"@clare.ai",
	}
	for _, email := range rejected {
		if IsAllowedCompanyEmail(email) {
			t.Fatalf("%q should be rejected", email)
		}
	}
}
```

- [ ] **Step 2: Run email tests and verify failure**

Run:

```bash
cd apps/api
go test ./internal/domain/identity -count=1
```

Expected: fail because the package does not exist or exported symbols are undefined.

- [ ] **Step 3: Implement email rules**

Create `apps/api/internal/domain/identity/email.go`:

```go
package identity

import (
	"fmt"
	"strings"
)

const AllowedDomain = "clare.ai"

func NormalizeEmail(email string) (string, error) {
	normalized := strings.ToLower(strings.TrimSpace(email))
	parts := strings.Split(normalized, "@")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return "", fmt.Errorf("invalid email address")
	}
	return normalized, nil
}

func IsAllowedCompanyEmail(email string) bool {
	normalized, err := NormalizeEmail(email)
	if err != nil {
		return false
	}
	return strings.HasSuffix(normalized, "@"+AllowedDomain) &&
		strings.Count(normalized, "@") == 1 &&
		strings.Split(normalized, "@")[1] == AllowedDomain
}
```

- [ ] **Step 4: Run email tests and verify pass**

Run:

```bash
cd apps/api
go test ./internal/domain/identity -count=1
```

Expected: pass.

- [ ] **Step 5: Commit company email rules**

Run:

```bash
git add apps/api/internal/domain/identity
git commit -m "feat: add identity domain rules"
```

Expected: commit includes only identity files.

## Task 5: Policy Types And Permission Summary

**Files:**

- Create: `apps/api/internal/domain/policy/types.go`
- Create: `apps/api/internal/domain/policy/permissions.go`
- Create: `apps/api/internal/domain/policy/permissions_test.go`

- [ ] **Step 1: Write failing permission summary tests**

Create `apps/api/internal/domain/policy/permissions_test.go`:

```go
package policy

import "testing"

func TestPermissionSummaryByRole(t *testing.T) {
	tests := []struct {
		role Role
		want PermissionSummary
	}{
		{RoleDev, PermissionSummary{}},
		{RoleQA, PermissionSummary{CanSubmitChanges: true}},
		{RoleTL, PermissionSummary{CanDirectApply: true, CanViewSecretDirectly: true, CanApproveRequests: true, CanSubmitChanges: true}},
		{RoleEM, PermissionSummary{CanDirectApply: true, CanViewSecretDirectly: true, CanApproveRequests: true, CanSubmitChanges: true}},
		{RoleSRE, PermissionSummary{CanManageUsers: true, CanDirectApply: true, CanViewSecretDirectly: true, CanApproveRequests: true, CanSubmitChanges: true, CanRestore: true}},
		{RoleAdmin, PermissionSummary{CanManageUsers: true, CanDirectApply: true, CanViewSecretDirectly: true, CanApproveRequests: true, CanSubmitChanges: true, CanRestore: true}},
	}

	for _, tt := range tests {
		t.Run(string(tt.role), func(t *testing.T) {
			got := SummaryForRole(tt.role)
			if got != tt.want {
				t.Fatalf("SummaryForRole() = %+v, want %+v", got, tt.want)
			}
		})
	}
}
```

- [ ] **Step 2: Run permission tests and verify failure**

Run:

```bash
cd apps/api
go test ./internal/domain/policy -run TestPermissionSummaryByRole -count=1
```

Expected: fail because the package does not exist or exported symbols are undefined.

- [ ] **Step 3: Implement policy types**

Create `apps/api/internal/domain/policy/types.go`:

```go
package policy

type Role string

const (
	RoleDev   Role = "dev"
	RoleQA    Role = "qa"
	RoleTL    Role = "tl"
	RoleEM    Role = "em"
	RoleSRE   Role = "sre"
	RoleAdmin Role = "admin"
)

type Stage string

const (
	StageDev   Stage = "dev"
	StageStage Stage = "stage"
	StageProd  Stage = "prod"
)

type Action string

const (
	ActionReadPlain       Action = "read_plain"
	ActionEditFragment    Action = "edit_fragment"
	ActionDirectApply     Action = "direct_apply"
	ActionApproveRequest  Action = "approve_request"
	ActionRequestSecret   Action = "request_view_secret"
	ActionDirectSecret    Action = "direct_view_secret"
	ActionRotateSecret    Action = "rotate_secret"
	ActionRestore         Action = "restore"
	ActionManageUsers     Action = "manage_users"
)

type RequestType string

const (
	RequestTypeChangeConfig RequestType = "change_config"
	RequestTypeViewSecret   RequestType = "view_secret"
	RequestTypeRotateSecret RequestType = "rotate_secret"
	RequestTypeRestore      RequestType = "restore"
)

type Decision string

const (
	DecisionAllowed         Decision = "allowed"
	DecisionRequestRequired Decision = "request_required"
	DecisionApproveOnly     Decision = "approve_only"
	DecisionDenied          Decision = "denied"
)

type PermissionSummary struct {
	CanManageUsers        bool
	CanDirectApply        bool
	CanViewSecretDirectly bool
	CanApproveRequests    bool
	CanSubmitChanges      bool
	CanRestore            bool
}
```

- [ ] **Step 4: Implement permission summary**

Create `apps/api/internal/domain/policy/permissions.go`:

```go
package policy

func SummaryForRole(role Role) PermissionSummary {
	switch role {
	case RoleAdmin, RoleSRE:
		return PermissionSummary{
			CanManageUsers:        true,
			CanDirectApply:        true,
			CanViewSecretDirectly: true,
			CanApproveRequests:    true,
			CanSubmitChanges:      true,
			CanRestore:            true,
		}
	case RoleTL, RoleEM:
		return PermissionSummary{
			CanDirectApply:        true,
			CanViewSecretDirectly: true,
			CanApproveRequests:    true,
			CanSubmitChanges:      true,
		}
	case RoleQA:
		return PermissionSummary{CanSubmitChanges: true}
	default:
		return PermissionSummary{}
	}
}
```

- [ ] **Step 5: Run permission tests and verify pass**

Run:

```bash
cd apps/api
go test ./internal/domain/policy -run TestPermissionSummaryByRole -count=1
```

Expected: pass.

## Task 6: Built-In Policy Evaluator

**Files:**

- Create: `apps/api/internal/domain/policy/evaluator.go`
- Create: `apps/api/internal/domain/policy/evaluator_test.go`

- [ ] **Step 1: Write failing policy evaluator tests**

Create `apps/api/internal/domain/policy/evaluator_test.go`:

```go
package policy

import "testing"

func TestEvaluateNonQADevRules(t *testing.T) {
	tests := []struct {
		name string
		in   Input
		want Output
	}{
		{
			name: "dev edit requires request and tl or sre approval",
			in:   Input{ActorRole: RoleDev, Action: ActionEditFragment, Stage: StageDev, IsQAEnvironment: false, HasScopeAccess: true},
			want: Output{Decision: DecisionRequestRequired, ActorRole: RoleDev, RequiredApproverRole: "tl_or_sre", ApprovalRule: "non_qa_dev_dev_requires_tl_or_sre"},
		},
		{
			name: "tl direct apply allowed",
			in:   Input{ActorRole: RoleTL, Action: ActionDirectApply, Stage: StageDev, IsQAEnvironment: false, HasScopeAccess: true},
			want: Output{Decision: DecisionAllowed, ActorRole: RoleTL},
		},
		{
			name: "em direct apply allowed",
			in:   Input{ActorRole: RoleEM, Action: ActionDirectApply, Stage: StageDev, IsQAEnvironment: false, HasScopeAccess: true},
			want: Output{Decision: DecisionAllowed, ActorRole: RoleEM},
		},
		{
			name: "sre direct apply allowed",
			in:   Input{ActorRole: RoleSRE, Action: ActionDirectApply, Stage: StageDev, IsQAEnvironment: false, HasScopeAccess: true},
			want: Output{Decision: DecisionAllowed, ActorRole: RoleSRE},
		},
	}

	assertPolicyOutputs(t, tests)
}

func TestEvaluateQADevRules(t *testing.T) {
	tests := []struct {
		name string
		in   Input
		want Output
	}{
		{
			name: "dev denied in qa environment",
			in:   Input{ActorRole: RoleDev, Action: ActionEditFragment, Stage: StageDev, IsQAEnvironment: true, HasScopeAccess: true},
			want: Output{Decision: DecisionDenied, ActorRole: RoleDev},
		},
		{
			name: "qa change requires sre approval",
			in:   Input{ActorRole: RoleQA, Action: ActionEditFragment, Stage: StageDev, IsQAEnvironment: true, HasScopeAccess: true},
			want: Output{Decision: DecisionRequestRequired, ActorRole: RoleQA, RequiredApproverRole: "sre", ApprovalRule: "qa_dev_requires_sre"},
		},
		{
			name: "sre direct apply allowed",
			in:   Input{ActorRole: RoleSRE, Action: ActionDirectApply, Stage: StageDev, IsQAEnvironment: true, HasScopeAccess: true},
			want: Output{Decision: DecisionAllowed, ActorRole: RoleSRE},
		},
	}

	assertPolicyOutputs(t, tests)
}

func TestEvaluateStageAndProdRules(t *testing.T) {
	tests := []struct {
		name string
		in   Input
		want Output
	}{
		{
			name: "dev denied in prod",
			in:   Input{ActorRole: RoleDev, Action: ActionEditFragment, Stage: StageProd, HasScopeAccess: true},
			want: Output{Decision: DecisionDenied, ActorRole: RoleDev},
		},
		{
			name: "tl prod change requires sre approval",
			in:   Input{ActorRole: RoleTL, Action: ActionEditFragment, Stage: StageProd, HasScopeAccess: true},
			want: Output{Decision: DecisionRequestRequired, ActorRole: RoleTL, RequiredApproverRole: "sre", ApprovalRule: "stage_prod_requires_sre"},
		},
		{
			name: "em stage change requires sre approval",
			in:   Input{ActorRole: RoleEM, Action: ActionEditFragment, Stage: StageStage, HasScopeAccess: true},
			want: Output{Decision: DecisionRequestRequired, ActorRole: RoleEM, RequiredApproverRole: "sre", ApprovalRule: "stage_prod_requires_sre"},
		},
		{
			name: "sre prod direct apply allowed",
			in:   Input{ActorRole: RoleSRE, Action: ActionDirectApply, Stage: StageProd, HasScopeAccess: true},
			want: Output{Decision: DecisionAllowed, ActorRole: RoleSRE},
		},
	}

	assertPolicyOutputs(t, tests)
}

func TestEvaluateSecretViewAndRestoreRules(t *testing.T) {
	tests := []struct {
		name string
		in   Input
		want Output
	}{
		{
			name: "dev secret view requires request",
			in:   Input{ActorRole: RoleDev, Action: ActionDirectSecret, Stage: StageDev, HasScopeAccess: true, RequestType: RequestTypeViewSecret},
			want: Output{Decision: DecisionRequestRequired, ActorRole: RoleDev, RequiredApproverRole: "tl_or_sre", ApprovalRule: "view_secret_requires_elevated_approval"},
		},
		{
			name: "tl direct secret flow allowed",
			in:   Input{ActorRole: RoleTL, Action: ActionDirectSecret, Stage: StageDev, HasScopeAccess: true, RequestType: RequestTypeViewSecret},
			want: Output{Decision: DecisionAllowed, ActorRole: RoleTL},
		},
		{
			name: "restore requires sre approval for tl",
			in:   Input{ActorRole: RoleTL, Action: ActionRestore, Stage: StageProd, HasScopeAccess: true, RequestType: RequestTypeRestore},
			want: Output{Decision: DecisionRequestRequired, ActorRole: RoleTL, RequiredApproverRole: "sre", ApprovalRule: "restore_requires_sre"},
		},
		{
			name: "sre restore allowed",
			in:   Input{ActorRole: RoleSRE, Action: ActionRestore, Stage: StageProd, HasScopeAccess: true, RequestType: RequestTypeRestore},
			want: Output{Decision: DecisionAllowed, ActorRole: RoleSRE},
		},
	}

	assertPolicyOutputs(t, tests)
}

func TestEvaluateRequiresScopeAccess(t *testing.T) {
	got := Evaluate(Input{ActorRole: RoleSRE, Action: ActionDirectApply, Stage: StageDev, HasScopeAccess: false})
	if got.Decision != DecisionDenied {
		t.Fatalf("Evaluate() decision = %q, want denied", got.Decision)
	}
}

func assertPolicyOutputs(t *testing.T, tests []struct {
	name string
	in   Input
	want Output
}) {
	t.Helper()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Evaluate(tt.in)
			if got.Decision != tt.want.Decision ||
				got.ActorRole != tt.want.ActorRole ||
				got.RequiredApproverRole != tt.want.RequiredApproverRole ||
				got.ApprovalRule != tt.want.ApprovalRule {
				t.Fatalf("Evaluate() = %+v, want %+v", got, tt.want)
			}
			if got.Reason == "" {
				t.Fatalf("Evaluate() reason should be non-empty")
			}
		})
	}
}
```

- [ ] **Step 2: Run policy evaluator tests and verify failure**

Run:

```bash
cd apps/api
go test ./internal/domain/policy -run 'TestEvaluate' -count=1
```

Expected: fail because evaluator symbols are undefined.

- [ ] **Step 3: Implement policy evaluator**

Create `apps/api/internal/domain/policy/evaluator.go`:

```go
package policy

type Input struct {
	ActorRole       Role
	Action          Action
	Stage           Stage
	IsQAEnvironment bool
	HasScopeAccess  bool
	RequestType      RequestType
}

type Output struct {
	Decision             Decision
	ActorRole            Role
	RequiredApproverRole string
	ApprovalRule         string
	Reason               string
}

func Evaluate(input Input) Output {
	if input.Action != ActionManageUsers && !input.HasScopeAccess {
		return denied(input, "Actor does not have access to this service and environment scope.")
	}

	switch input.Action {
	case ActionReadPlain:
		return Output{Decision: DecisionAllowed, ActorRole: input.ActorRole, Reason: "Plain configuration reads are allowed within scope."}
	case ActionManageUsers:
		return manageUsers(input)
	case ActionApproveRequest:
		return approveRequest(input)
	case ActionDirectSecret:
		return directSecret(input)
	case ActionRequestSecret:
		return requestSecret(input)
	case ActionRestore:
		return restore(input)
	case ActionRotateSecret:
		return writeLike(input)
	case ActionEditFragment, ActionDirectApply:
		return writeLike(input)
	default:
		return denied(input, "Unsupported action.")
	}
}

func manageUsers(input Input) Output {
	if input.ActorRole == RoleAdmin || input.ActorRole == RoleSRE {
		return Output{Decision: DecisionAllowed, ActorRole: input.ActorRole, Reason: "Administrative role can manage users."}
	}
	return denied(input, "Only admin and SRE can manage users.")
}

func approveRequest(input Input) Output {
	switch input.ActorRole {
	case RoleTL, RoleEM, RoleSRE, RoleAdmin:
		return Output{Decision: DecisionApproveOnly, ActorRole: input.ActorRole, Reason: "Role can approve matching requests within scope."}
	default:
		return denied(input, "Role cannot approve requests.")
	}
}

func requestSecret(input Input) Output {
	if input.ActorRole == RoleDev {
		return Output{Decision: DecisionRequestRequired, ActorRole: input.ActorRole, RequiredApproverRole: "tl_or_sre", ApprovalRule: "view_secret_requires_elevated_approval", Reason: "Dev users require approval before secret view."}
	}
	return Output{Decision: DecisionAllowed, ActorRole: input.ActorRole, Reason: "Elevated role can initiate the dedicated secret-view flow."}
}

func directSecret(input Input) Output {
	switch input.ActorRole {
	case RoleTL, RoleEM, RoleSRE, RoleAdmin:
		return Output{Decision: DecisionAllowed, ActorRole: input.ActorRole, Reason: "Elevated role can use direct dedicated secret-view flow."}
	default:
		return Output{Decision: DecisionRequestRequired, ActorRole: input.ActorRole, RequiredApproverRole: "tl_or_sre", ApprovalRule: "view_secret_requires_elevated_approval", Reason: "Default dev users require approval for secret view."}
	}
}

func restore(input Input) Output {
	if input.ActorRole == RoleSRE || input.ActorRole == RoleAdmin {
		return Output{Decision: DecisionAllowed, ActorRole: input.ActorRole, Reason: "SRE or admin can execute restore within scope."}
	}
	if input.ActorRole == RoleTL || input.ActorRole == RoleEM {
		return Output{Decision: DecisionRequestRequired, ActorRole: input.ActorRole, RequiredApproverRole: "sre", ApprovalRule: "restore_requires_sre", Reason: "Restore requires SRE approval."}
	}
	return denied(input, "Role cannot restore this scope.")
}

func writeLike(input Input) Output {
	if input.Stage == StageDev && input.IsQAEnvironment {
		return qaDevWrite(input)
	}
	if input.Stage == StageDev {
		return nonQADevWrite(input)
	}
	if input.Stage == StageStage || input.Stage == StageProd {
		return stageProdWrite(input)
	}
	return denied(input, "Unknown environment stage.")
}

func nonQADevWrite(input Input) Output {
	switch input.ActorRole {
	case RoleSRE, RoleAdmin, RoleTL, RoleEM:
		return Output{Decision: DecisionAllowed, ActorRole: input.ActorRole, Reason: "Elevated role can apply non-QA dev changes within scope."}
	case RoleDev, RoleQA:
		return Output{Decision: DecisionRequestRequired, ActorRole: input.ActorRole, RequiredApproverRole: "tl_or_sre", ApprovalRule: "non_qa_dev_dev_requires_tl_or_sre", Reason: "Non-QA dev changes require TL or SRE approval."}
	default:
		return denied(input, "Role cannot edit non-QA dev scope.")
	}
}

func qaDevWrite(input Input) Output {
	switch input.ActorRole {
	case RoleSRE, RoleAdmin:
		return Output{Decision: DecisionAllowed, ActorRole: input.ActorRole, Reason: "SRE or admin can apply QA dev changes within scope."}
	case RoleQA:
		return Output{Decision: DecisionRequestRequired, ActorRole: input.ActorRole, RequiredApproverRole: "sre", ApprovalRule: "qa_dev_requires_sre", Reason: "QA dev changes require SRE approval."}
	default:
		return denied(input, "Only QA and SRE can modify QA dev environments.")
	}
}

func stageProdWrite(input Input) Output {
	switch input.ActorRole {
	case RoleSRE, RoleAdmin:
		return Output{Decision: DecisionAllowed, ActorRole: input.ActorRole, Reason: "SRE or admin can apply stage/prod changes within scope."}
	case RoleTL, RoleEM:
		return Output{Decision: DecisionRequestRequired, ActorRole: input.ActorRole, RequiredApproverRole: "sre", ApprovalRule: "stage_prod_requires_sre", Reason: "Stage and prod changes require SRE approval."}
	default:
		return denied(input, "Only TL, EM, SRE, or admin can submit stage/prod changes.")
	}
}

func denied(input Input, reason string) Output {
	return Output{Decision: DecisionDenied, ActorRole: input.ActorRole, Reason: reason}
}
```

- [ ] **Step 4: Run policy evaluator tests and verify pass**

Run:

```bash
cd apps/api
go test ./internal/domain/policy -count=1
```

Expected: pass.

- [ ] **Step 5: Commit policy domain**

Run:

```bash
git add apps/api/internal/domain/policy
git commit -m "feat: add built-in policy domain"
```

Expected: commit includes only policy files.

## Task 7: Wire Policy Evaluate Stub To Domain Evaluator

**Files:**

- Modify: `apps/api/internal/logic/policy/evaluatepolicylogic.go`

- [ ] **Step 1: Inspect current logic signature**

Run:

```bash
cd apps/api
sed -n '1,200p' internal/logic/policy/evaluatepolicylogic.go
sed -n '1,120p' internal/types/types.go
```

Expected: generated logic returns a scaffold response and uses Module 01 API types.

- [ ] **Step 2: Update evaluate policy logic to call domain package**

Modify `apps/api/internal/logic/policy/evaluatepolicylogic.go` so it maps `types.PolicyEvaluateRequest` fields into `policy.Input`, calls `policy.Evaluate`, and returns `types.PolicyEvaluateResponse`. Use local helper functions in the same file:

```go
func toDomainRole(role string) policydomain.Role {
	switch role {
	case "qa":
		return policydomain.RoleQA
	case "tl":
		return policydomain.RoleTL
	case "em":
		return policydomain.RoleEM
	case "sre":
		return policydomain.RoleSRE
	case "admin":
		return policydomain.RoleAdmin
	default:
		return policydomain.RoleDev
	}
}

func toDomainStage(environment string) policydomain.Stage {
	switch {
	case strings.Contains(environment, "prod"):
		return policydomain.StageProd
	case strings.Contains(environment, "stage"), strings.Contains(environment, "st-"):
		return policydomain.StageStage
	default:
		return policydomain.StageDev
	}
}

func isQAEnvironment(environment string) bool {
	return strings.Contains(environment, "qa")
}
```

Keep this as temporary transport mapping only; full session-derived actor role wiring belongs to Module 05. Use `dev` as the default actor role until auth/session runtime exists.

- [ ] **Step 3: Run package tests**

Run:

```bash
cd apps/api
go test ./internal/logic/policy ./internal/domain/policy -count=1
```

Expected: pass.

- [ ] **Step 4: Commit logic integration**

Run:

```bash
git add apps/api/internal/logic/policy/evaluatepolicylogic.go
git commit -m "feat: route policy evaluation through domain"
```

Expected: commit includes only evaluate policy logic.

## Task 8: Full Module Verification

**Files:**

- All Module 03 files

- [ ] **Step 1: Format Go code**

Run:

```bash
cd apps/api
gofmt -w internal/domain internal/logic/policy/evaluatepolicylogic.go
```

Expected: no formatting diff remains.

- [ ] **Step 2: Validate API contract**

Run:

```bash
cd apps/api
goctl api validate --api api/configcenter.api
```

Expected: `api format ok`.

- [ ] **Step 3: Run backend tests**

Run:

```bash
npm run test:api
cd apps/api && go test ./...
```

Expected: pass.

- [ ] **Step 4: Verify sqlc generated code remains stable**

Run:

```bash
cd apps/api
sqlc generate
git diff --exit-code -- internal/repository/db
```

Expected: no diff in generated sqlc code.

- [ ] **Step 5: Review worktree scope**

Run:

```bash
git status --short
```

Expected: Module 03 source files are committed or staged intentionally. Pre-existing user docs/prototype/screenshot changes may remain unstaged and must not be included in Module 03 commits.

## Self-Review

Spec coverage:

- Request lifecycle transitions from spec section 7.2 are covered by Task 2.
- `completed -> draft` invalid transition is covered by `TestApplyRejectsInvalidTransitions`.
- `finalize_failed` non-terminal operator-resolution semantics are covered by `TestTerminalAndOperatorResolutionSemantics`.
- Secret-view lifecycle and single-use behavior from spec section 7.3 are covered by Task 3.
- `@clare.ai` validation is covered by Task 4.
- Built-in approval rules for non-QA dev, QA dev, stage/prod, secret view, and restore are covered by Task 6.
- Handler persistence, request workflow APIs, source adapters, and secret consume implementation are intentionally excluded.

Placeholder scan:

- No task relies on unspecified functions or missing constants.
- Every code-writing task includes concrete package names, function names, and expected test commands.
- Temporary `EvaluatePolicyLogic` role derivation is explicitly scoped until auth/session module supplies actor role.

Type consistency:

- Request state constants match the migration/API string values.
- Secret-view state constants match the migration/API string values.
- Policy decision constants match `allowed`, `request_required`, `approve_only`, and `denied` from the backend spec.
- Permission summary names can map directly to Module 01 API response fields in later modules.
