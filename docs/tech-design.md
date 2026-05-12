# WATI Config Center Technical Design

> Version: v1.1
> Date: 2026-04-16
> Status: Draft
> Audience: Developers and SRE

## 1. Overview

This document defines the engineering design for WATI Config Center as an implementation-preparation reference. It describes the control-plane boundary, core objects, backend interface model, workflow state transitions, and approval or permission rules without describing code-level implementation.

The UI and interaction model for these workflows is documented separately in `docs/ui-design.md`. This document remains focused on backend interface semantics, workflow state transitions, and approval or permission rules.

Config Center is a configuration control plane for imported existing sources.

It is:

- a unified surface for live read access, controlled changes, request-governed secret viewing, version tracking, and restore orchestration
- scoped to `service + environment`, including real environment names such as `mt-dev-inbox`, `st-stage`, `mt-prod`, and `eu-prod`
- aligned to the managed fragments that matter to a service in a given environment

It is not:

- a replacement for Git, Kubernetes, Secret Manager, or NFS
- a deployment system
- a code structure or implementation document

Source systems remain authoritative for their native state. Config Center adds coordination, safety, and auditability on top of them.

The control model covers these source patterns:

- Filestore-backed configuration files mounted into GKE workloads
- Helm values files that expose service-relevant `configmap` fragments
- Kubernetes `Secret` resources referenced by GKE workloads
- Cloud Run configuration JSON files containing `envs` and `envs_secret`, where `envs_secret` binds environment variables to Secret Manager secrets

The system is composed of the following logical components:

- `API and UI surface`
- `Authentication and session layer`
- `Registry`
- `Connector layer`
- `Change orchestrator`
- `Version and request control`
- `Security and audit`
- `Backup and restore support`

```mermaid
graph TB
    Client[User / UI] --> API[API Surface]
    API --> Auth[Authentication and Session Layer]
    API --> Registry[Registry]
    API --> Orch[Change Orchestrator]
    API --> Version[Version and Request Control]
    API --> Sec[Security and Audit]
    API --> Conn[Connector Layer]
    Conn --> Git[Git Sources]
    Conn --> K8s[Kubernetes]
    Conn --> NFS[Filestore NFS]
    Conn --> SM[Secret Manager]
    Orch --> Backup[Backup / Restore Support]
```

### 1.1 Core Domain Units

The system uses these core objects:

- `user`: a locally managed identity record keyed by company email
- `session`: a server-side login session bound to an authenticated browser user
- `service`: a deployable unit or monolithic chart unit whose configuration is managed by the control plane
- `environment`: a target context used to scope reads, writes, secret-view requests, and restore actions
- `source`: a native configuration resource imported into Config Center, such as a Helm values file, Cloud Run config file, Kubernetes `Secret` resource, Filestore file, or Secret Manager secret
- `fragment`: the exact editable portion of a native source exposed to the product, such as `configmap[common].data`, `envs`, or a managed Filestore file body
- `request`: the governed workflow record for approval-backed actions such as `change_config` and `view_secret`
- `source_version`: the control-plane notion of a durable source version
- `restore_job`: a tracked restore action that applies a prior source version as a new controlled current state

## 2. Backend API Design

This section defines the backend API model at semantic level. It explains what API groups exist, what scope they operate on, and how fragment-oriented editing is exposed to clients.

### 2.1 API Design Principles

The API surface follows these rules:

- Google login is used only for Web user identity
- only `@clare.ai` users can sign in
- API access is session-based and serves the Web frontend only
- the system does not expose machine-to-machine API authentication in v1
- all resources are scoped by `service + environment`
- reads and writes operate on imported managed sources and fragments only
- fragment editing is exposed as whole-fragment native editing, not item-level patching
- viewing a secret is a dedicated workflow, not a normal read
- rollback is a controlled restore action from an earlier saved state or backup

### 2.2 Resource Scope and Identifiers

The main API-facing identifiers are:

- `user`
- `session`
- `service`
- `environment`
- `source`
- `fragment`
- `request`
- `source_version`
- `restore_job`

For most workflows, the effective operational key is:

- `email` for user identity and local authorization lookup
- `service + environment` for authorization and serialization
- `service + environment + fragment` for interactive reads and edits

### 2.3 Authentication and Session APIs

Authentication and session APIs support the Web login flow only.

They support:

- redirect to Google login
- Google callback handling
- current session inspection
- logout

Authentication path semantics:

1. browser starts `Continue with Google`
2. backend redirects to Google OpenID Connect login
3. Google returns the authenticated user to the backend callback
4. backend validates identity and confirms the user belongs to `@clare.ai`
5. backend finds or creates the local user by email
6. backend creates a server-side session
7. browser receives a secure session cookie

User synchronization rules:

- `email` is the local identity key
- first login creates a local user automatically
- the default first-login role is `dev`
- default first-login authorization is product-wide read-only access to non-sensitive configuration
- local role and scope assignments remain authoritative after user creation

Session rules:

- session cookies are `Secure` and `HttpOnly`
- write actions must be protected against CSRF
- session expiration returns the user to the login flow
- permissions are evaluated server-side on each request rather than stored in the cookie

### 2.4 Read APIs

Read APIs answer these questions:

- what managed fragments exist for a given `service + environment`
- what current values or masked values are visible
- what source and native location a fragment belongs to
- what history or restore metadata is currently associated with the scope

Read path semantics:

1. client selects `service + environment`
2. registry resolves relevant managed sources and fragments
3. connectors read native state
4. security rules determine `plain` or `masked` rendering
5. unified response is assembled

The control plane does not maintain a separate internal configuration source of truth. Current values are always fetched from imported native sources.

### 2.5 Change APIs

Change APIs create and operate on governed `request` records of type `change_config`.

They support:

- draft creation
- fragment update submission
- fragment deletion inside the managed fragment boundary
- approval-driven apply
- direct apply for actors with explicit privilege

Write path semantics:

1. client selects a managed fragment within `service + environment`
2. control plane loads the current native fragment
3. the fragment is rendered in native text format with sensitivity-aware masking
4. user edits the whole fragment
5. syntax validation and revision checks run
6. a redacted native diff is reviewed
7. full native-resource backup is captured
8. connectors apply the write to the source
9. execution, backup reference, and audit state are recorded
10. deletions apply only to fields, entries, or bindings inside the managed fragment; deleting imported sources themselves is out of scope

### 2.6 View Secret APIs

View-secret APIs support controlled access to masked values through governed `request` records of type `view_secret`.

They must remain separate from normal fragment reads because viewing a secret is a governed workflow with:

- explicit authorization
- time-bounded access
- single-use controls where applicable
- no cacheable plaintext response
- no client-side persistence of plaintext
- full observability and audit redaction

The view-secret path is:

1. client initiates a dedicated `view_secret` request
2. authorization and approval are evaluated
3. secret-view constraints are enforced
4. plaintext is returned only through the governed secret-view path
5. audit and observability remain redacted

### 2.7 Version and Restore APIs

Version and restore APIs support:

- inspection of saved state or backup history
- inspection of `source_version`
- restore request creation
- restore execution tracking through `restore_job`

Rollback path semantics:

1. user selects an earlier saved state or backup
2. restore request is evaluated through control rules
3. restore runs as a controlled workflow from prior history
4. a new current state is recorded on success

### 2.8 Source-Specific API Behavior

The same API families exist across sources, but resource semantics vary by source type.

#### Helm Values

- source: full values file
- editable unit: managed fragment such as `configmap[api].data`, `configmap[common].data`, or `configmap[whatsapp_inbox].data`
- restriction: clients never edit the entire values file through Config Center

#### Kubernetes `Secret`

- source: native secret resource
- editable unit: full secret payload rendered in a native YAML-oriented form

#### Cloud Run `envs`

- source: service environment JSON file
- editable unit: the `envs` fragment inside that file

#### Cloud Run `envs_secret`

Cloud Run `envs_secret` is a composite interaction model:

- the repo fragment stores the binding from environment variable name to `secret_key_ref`
- the linked Secret Manager secret stores the actual value
- binding edits modify only the repo fragment
- `view_secret` and rotation apply to the linked Secret Manager secret through a dedicated flow
- rollback must distinguish binding rollback from linked secret-value rollback

This means the backend API model must separate:

- binding-oriented change operations
- linked-secret secret-view operations
- linked-secret rotation operations
- binding rollback and linked-secret rollback

#### Filestore / NFS

- source: mounted configuration file or registered file fragment
- editable unit: registered native file content
- rendering rule: masking rules apply before the fragment is returned to the client

## 3. State Machine Design

This section defines the lifecycle states and transitions for the main control-plane workflows.

### 3.1 Common Transition Rules

The following rules apply across workflows:

- all authenticated access starts from a valid Web session
- changes are serialized by `service + environment`
- the system must prevent overlapping writes in the same operational scope
- idempotency must prevent duplicate effects for the same intended action
- before apply, the system must confirm that the targeted source is still in the expected state
- the system does not perform item-level merge logic or automatic three-way merges
- if a native source changes between draft preparation and apply, the workflow becomes `conflicted` and must be re-reviewed against the latest native state

### 3.2 `request` State Machine

`request` is the primary approval-backed lifecycle. The main request types are:

- `change_config`
- `view_secret`

Core states:

- `draft`
- `pending_approval`
- `approved`
- `executing`
- `conflicted`
- `failed`
- `completed`
- `finalize_failed`

Transitions:

- `draft -> pending_approval`
  - actor submits a governed request without direct-apply privilege
- `draft -> approved`
  - actor has direct-apply privilege or equivalent direct secret-view privilege
- `pending_approval -> approved`
  - approver approves
- `pending_approval -> failed`
  - approval is rejected or expires
- `approved -> executing`
  - orchestrator starts work
- `executing -> conflicted`
  - expected revision no longer matches current native state for a `change_config` request
- `executing -> failed`
  - write or validation step fails before success is established
- `executing -> completed`
  - request side effects complete successfully
- `executing -> finalize_failed`
  - source write succeeds but post-apply recording is incomplete
- `conflicted -> draft`
  - actor reloads the latest state and re-prepares the request
- `failed -> draft`
  - actor retries with a corrected request

Prohibited transitions:

- `completed -> draft`
- `completed -> approved`
- `failed -> completed` without a new execution attempt

For `view_secret`, execution is the governed secret-view delivery path. For `change_config`, execution is source mutation plus backup and audit finalization.

### 3.3 `restore_job` State Machine

Restore is a controlled workflow, not a history mutation.

Core states:

- `draft`
- `pending_approval`
- `approved`
- `executing`
- `failed`
- `completed`
- `finalize_failed`

Transitions mirror `request`, but the target action is restoring from earlier saved state or backup rather than applying new edited content.

### 3.4 Compensation and Partial-Success Handling

Multi-step changes must be reasoned about as recoverable workflows.

The system must track enough state to determine whether a partially applied change:

- can continue
- must be compensated
- must be reviewed by an operator

`finalize_failed` exists specifically for cases where the control plane must preserve the fact that source state changed even though metadata finalization did not complete cleanly.

## 4. Approval and Permission Matrix

This section defines actor categories, authentication boundary, authorization boundary, approval rules, and action matrix.

### 4.1 Authentication and Authorization Boundary

Google login confirms who the user is. Local `Users & Roles` data decides what the user can do.

The system follows these rules:

- only `@clare.ai` Google Workspace accounts can sign in
- email is the local user key
- first login creates a local user with role `dev`
- local role and scope assignments remain authoritative after user creation

### 4.2 Authorization Boundary

The primary authorization boundary is `service + environment`.

A user may have different privileges across different scopes. The system must distinguish:

- interactive users
- privileged operators
- approvers

Least privilege remains a core rule. The control plane must not require broad unnecessary access in order to perform routine operations.

### 4.3 Actor Categories

The baseline actor categories are:

- `Normal Developer`
- `TL / Decision-Maker`
- `Approver`
- `Privileged Operator`

Definitions:

- `Normal Developer`: can inspect and propose changes within assigned scope but does not hold direct apply or direct secret-view access by default
- `TL / Decision-Maker`: can directly apply approved classes of changes within assigned scope and can use the dedicated secret-view flow directly
- `Approver`: can approve change-config or view-secret requests but does not necessarily execute them
- `Privileged Operator`: operational role with elevated recovery or emergency permissions

First-login default:

- every newly created Google user starts as `dev`
- default `dev` access is product-wide read-only access to non-sensitive configuration
- default `dev` access does not include secret viewing, approval, direct apply, or restore execution

### 4.4 Approval Rules

The approval model follows these rules:

- standard users submit governed requests
- direct apply is reserved for explicitly privileged actors
- view-secret for masked values uses a dedicated flow
- normal developers require request plus approval before plaintext is shown
- authorized viewers, including TL and other explicitly approved operators, may use the dedicated secret-view flow directly
- rollback may require stricter approval than normal edit actions, depending on role and scope
- Cloud Run linked-secret rotation and binding edits may be permissioned differently

### 4.5 Permission Matrix

`Allowed` means the action can be performed directly within assigned scope.  
`Request` means the actor can initiate the action but not execute it without approval.  
`Approve only` means the actor can approve but is not assumed to execute.  
`Scoped` means the action is allowed only for explicitly authorized people or operator paths.

| Action | Normal Developer | TL / Decision-Maker | Approver | Privileged Operator |
| --- | --- | --- | --- | --- |
| View plain values | Allowed | Allowed | Allowed | Allowed |
| View masked values | Masked only | Masked only | Masked only | Masked only |
| Request view secret | Scoped | Allowed | Allowed | Allowed |
| Use dedicated secret-view flow directly | Request | Allowed | Scoped | Allowed |
| Approve view secret | No | Scoped | Allowed | Allowed |
| Edit fragment | Scoped | Allowed | Scoped | Allowed |
| Submit change request | Scoped | Allowed | Scoped | Allowed |
| Direct apply | No | Allowed | Scoped | Allowed |
| Rotate linked secret value | Request | Allowed | Scoped | Allowed |
| Edit Cloud Run secret binding | Request | Allowed | Scoped | Allowed |
| Execute rollback | Request | Allowed | Scoped | Allowed |

### 4.5 Rendering and Masking Rules

The UI and API use a two-class rendering model:

- `plain`
- `masked`

Masked values are hidden by default.

When a masked field is not visible, the editor renders a stable placeholder. If the placeholder remains unchanged, the underlying value is preserved. If the placeholder is replaced, the system treats that as a sensitive update.

For NFS-backed files and YAML or JSON fragments, sensitivity can be classified from field names, paths, or naming patterns such as `*_TOKEN`, `*_PASSWORD`, `*_SECRET`, and `*_API_KEY`.

## 5. Supporting Design Notes

### 5.1 Backup and Restore Material

The system must preserve sufficient recoverable material and history metadata to support restore semantics and inspection of prior state.

### 5.2 Operational Signals

The system should expose engineering-facing control indicators such as:

- login success and failure rate
- write success and conflict rate
- request volume by `change_config` and `view_secret`
- restore usage and restore outcome
- sensitive access activity

### 5.3 Storage and Persistence Principles

The system needs persistent state for:

- users
- sessions
- source registration
- fragment definitions and selectors
- user and access metadata
- controlled change records
- version chains
- restore jobs
- audit records
- backup or snapshot references
- secret binding references for sources that separate repo bindings from Secret Manager values

Storage principles:

- persist what is needed for coordination, auditability, and recovery
- keep version-chain semantics explicit
- keep auditability explicit
- avoid plaintext secret values in metadata storage

## 6. Non-Goals and Implementation Leave-Behind

This document does not define:

- code structure
- package layout
- migration syntax
- concrete HTTP paths
- handler signatures
- test layout
- implementation task breakdown

Those belong in implementation planning, not in this technical design.
