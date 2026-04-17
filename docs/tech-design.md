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

- a unified surface for read access, controlled changes, version tracking, drift handling, and restore orchestration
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
- `Registry`
- `Connector layer`
- `Change orchestrator`
- `Version and drift control`
- `Security and audit`
- `Backup and restore support`

```mermaid
graph TB
    Client[User / UI / Automation] --> API[API Surface]
    API --> Registry[Registry]
    API --> Orch[Change Orchestrator]
    API --> Drift[Version and Drift Control]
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

- `service`: a deployable unit or monolithic chart unit whose configuration is managed by the control plane
- `environment`: a target context used to scope reads, writes, drift inspection, and restore actions
- `source`: a native configuration resource imported into Config Center, such as a Helm values file, Cloud Run config file, Kubernetes `Secret` resource, Filestore file, or Secret Manager secret
- `fragment`: the exact editable portion of a native source exposed to the product, such as `configmap[common].data`, `envs`, or a managed Filestore file body
- `change_request`: the only valid write entry point; it captures actor, scope, intent, safety context, execution status, and step history
- `source_version`: the control-plane notion of a durable source version
- `drift_record`: a record describing a mismatch between expected and observed state
- `restore_job`: a tracked restore action that applies a prior source version as a new controlled current state

## 2. Backend API Design

This section defines the backend API model at semantic level. It explains what API groups exist, what scope they operate on, and how fragment-oriented editing is exposed to clients.

### 2.1 API Design Principles

The API surface follows these rules:

- all resources are scoped by `service + environment`
- reads and writes operate on imported managed sources and fragments only
- fragment editing is exposed as whole-fragment native editing, not item-level patching
- secret reveal is a dedicated workflow, not a normal read
- rollback is a controlled restore action from an earlier saved state or backup

### 2.2 Resource Scope and Identifiers

The main API-facing identifiers are:

- `service`
- `environment`
- `source`
- `fragment`
- `change_request`
- `source_version`
- `drift_record`
- `restore_job`

For most workflows, the effective operational key is:

- `service + environment` for authorization and serialization
- `service + environment + fragment` for interactive reads and edits

### 2.3 Read APIs

Read APIs answer these questions:

- what managed fragments exist for a given `service + environment`
- what current values or masked values are visible
- what source and native location a fragment belongs to
- what history, drift, or restore metadata is currently associated with the scope

Read path semantics:

1. client selects `service + environment`
2. registry resolves relevant managed sources and fragments
3. connectors read native state
4. security rules determine `plain` or `masked` rendering
5. unified response is assembled

### 2.4 Change APIs

Change APIs create and operate on `change_request`.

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

### 2.5 Reveal APIs

Reveal APIs support controlled access to masked values.

They must remain separate from normal fragment reads because reveal is a governed workflow with:

- explicit authorization
- time-bounded access
- single-use controls where applicable
- no cacheable plaintext response
- no client-side persistence of plaintext
- full observability and audit redaction

The reveal path is:

1. client initiates a dedicated reveal flow
2. authorization and approval are evaluated
3. reveal constraints are enforced
4. plaintext is returned only through the governed reveal path
5. audit and observability remain redacted

### 2.6 Drift APIs

Drift APIs support:

- mismatch inspection
- drift classification
- repair planning
- reconcile request submission

Drift path semantics:

1. control plane evaluates expected versus observed state
2. a `drift_record` is produced when mismatch is detected
3. repair options are surfaced
4. repair runs as a controlled workflow rather than an ad hoc action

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
- reveal and rotation apply to the linked Secret Manager secret through a dedicated flow
- rollback must distinguish binding rollback from linked secret-value rollback

This means the backend API model must separate:

- binding-oriented change operations
- linked-secret reveal operations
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

- changes are serialized by `service + environment`
- the system must prevent overlapping writes in the same operational scope
- idempotency must prevent duplicate effects for the same intended action
- before apply, the system must confirm that the targeted source is still in the expected state
- the system does not perform item-level merge logic or automatic three-way merges
- if a native source changes between draft preparation and apply, the workflow becomes `conflicted` and must be re-reviewed against the latest native state

### 3.2 `change_request` State Machine

`change_request` is the primary write lifecycle.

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
  - actor submits a change without direct-apply privilege
- `draft -> approved`
  - actor has direct-apply privilege or an equivalent internal shortcut is applied
- `pending_approval -> approved`
  - approver approves
- `pending_approval -> failed`
  - approval is rejected or expires
- `approved -> executing`
  - orchestrator starts work
- `executing -> conflicted`
  - expected revision no longer matches current native state
- `executing -> failed`
  - write or validation step fails before success is established
- `executing -> completed`
  - write, backup reference, and finalize steps all succeed
- `executing -> finalize_failed`
  - source write succeeds but post-apply recording is incomplete
- `conflicted -> draft`
  - actor reloads the latest state and re-prepares the change
- `failed -> draft`
  - actor retries with a corrected request

Prohibited transitions:

- `completed -> draft`
- `completed -> approved`
- `failed -> completed` without a new execution attempt

### 3.3 Reveal Request State Machine

Reveal is governed separately from ordinary read behavior.

Core states:

- `draft`
- `pending_approval`
- `approved`
- `revealing`
- `completed`
- `failed`
- `expired`

Transitions:

- `draft -> approved`
  - actor already holds direct reveal privilege
- `draft -> pending_approval`
  - actor requires approval
- `pending_approval -> approved`
  - reveal request approved
- `pending_approval -> failed`
  - request denied
- `approved -> revealing`
  - governed reveal session begins
- `revealing -> completed`
  - plaintext delivered through the dedicated flow
- `approved -> expired`
  - reveal window lapses before use
- `revealing -> expired`
  - reveal session times out

### 3.4 `restore_job` State Machine

Restore is a controlled workflow, not a history mutation.

Core states:

- `draft`
- `pending_approval`
- `approved`
- `executing`
- `failed`
- `completed`
- `finalize_failed`

Transitions mirror `change_request`, but the target action is restoring from earlier saved state or backup rather than applying new edited content.

### 3.5 `drift_record` and Reconcile State Machine

Drift handling distinguishes discovery from repair.

Drift states:

- `detected`
- `triaged`
- `repair_pending`
- `repair_executing`
- `repaired`
- `accepted`
- `stale`

Transitions:

- `detected -> triaged`
  - operator or automation classifies the mismatch
- `triaged -> repair_pending`
  - a controlled repair path is selected
- `repair_pending -> repair_executing`
  - orchestrator begins repair
- `repair_executing -> repaired`
  - mismatch is corrected
- `triaged -> accepted`
  - mismatch is acknowledged and intentionally left as-is
- `detected -> stale`
  - source state changes and the original drift observation is no longer current

### 3.6 Compensation and Partial-Success Handling

Multi-step changes must be reasoned about as recoverable workflows.

The system must track enough state to determine whether a partially applied change:

- can continue
- must be compensated
- must be reviewed by an operator

`finalize_failed` exists specifically for cases where the control plane must preserve the fact that source state changed even though metadata finalization did not complete cleanly.

## 4. Approval and Permission Matrix

This section defines actor categories, authorization boundary, approval rules, and action matrix.

### 4.1 Authorization Boundary

The primary authorization boundary is `service + environment`.

A user may have different privileges across different scopes. The system must distinguish:

- interactive users
- automation actors
- privileged operators
- approvers

Least privilege remains a core rule. The control plane must not require broad unnecessary access in order to perform routine operations.

### 4.2 Actor Categories

The baseline actor categories are:

- `Normal Developer`
- `TL / Decision-Maker`
- `Approver`
- `Automation Actor`
- `Privileged Operator`

Definitions:

- `Normal Developer`: can inspect and propose changes within assigned scope but does not hold direct apply or direct reveal by default
- `TL / Decision-Maker`: can directly apply approved classes of changes within assigned scope and can use the dedicated reveal flow directly
- `Approver`: can approve change or reveal requests but does not necessarily execute them
- `Automation Actor`: machine principal used for controlled workflows and integrations
- `Privileged Operator`: operational role with elevated recovery or emergency permissions

### 4.3 Approval Rules

The approval model follows these rules:

- standard users submit `change_request`
- direct apply is reserved for explicitly privileged actors
- reveal for masked values uses a dedicated reveal flow
- normal developers require request plus approval before plaintext is shown
- authorized viewers, including TL and other explicitly approved operators, may use the dedicated reveal flow directly
- rollback may require stricter approval than normal edit actions, depending on role and scope
- Cloud Run linked-secret rotation and binding edits may be permissioned differently

### 4.4 Permission Matrix

`Allowed` means the action can be performed directly within assigned scope.  
`Request` means the actor can initiate the action but not execute it without approval.  
`Approve only` means the actor can approve but is not assumed to execute.  
`Scoped` means the action is allowed only for explicitly authorized machine or operator paths.

| Action | Normal Developer | TL / Decision-Maker | Approver | Automation Actor | Privileged Operator |
| --- | --- | --- | --- | --- | --- |
| View plain values | Allowed | Allowed | Allowed | Scoped | Allowed |
| View masked values | Masked only | Masked only | Masked only | Scoped | Masked only |
| Request reveal | Allowed | Allowed | Allowed | Scoped | Allowed |
| Use dedicated reveal flow directly | Request | Allowed | Scoped | Scoped | Allowed |
| Approve reveal | No | Scoped | Allowed | No | Allowed |
| Edit fragment | Allowed | Allowed | Scoped | Scoped | Allowed |
| Submit change request | Allowed | Allowed | Scoped | Scoped | Allowed |
| Direct apply | No | Allowed | Scoped | Scoped | Allowed |
| Rotate linked secret value | Request | Allowed | Scoped | Scoped | Allowed |
| Edit Cloud Run secret binding | Request | Allowed | Scoped | Scoped | Allowed |
| Execute rollback | Request | Allowed | Scoped | Scoped | Allowed |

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

- write success and conflict rate
- drift visibility and repair volume
- restore usage and restore outcome
- sensitive access activity

### 5.3 Storage and Persistence Principles

The system needs persistent state for:

- source registration
- fragment definitions and selectors
- user and access metadata
- controlled change records
- version chains
- drift records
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
