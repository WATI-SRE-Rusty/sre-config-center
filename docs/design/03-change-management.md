# Config Center Change Management

## Design Goals

- prevent concurrent conflicting writes
- make failure states explicit
- produce a durable version chain per managed source
- support drift convergence and controlled rollback
- ensure every write is replayable, auditable, and recoverable

## State Layers

Change safety depends on separating three state layers:

- `declared state`: source definitions in Git or registered file locations
- `managed state`: control-plane bookkeeping such as `change_request` and `source_version`
- `runtime state`: the actual live value in Kubernetes, Secret Manager, or NFS

Drift and restore semantics are defined in terms of differences between these layers.

## Change Request Model

`change_request` is the only supported entry point for writes. It records:

- actor
- target `service + environment`
- source type
- operation
- expected revision
- step history
- approval context
- final execution status

```mermaid
stateDiagram-v2
    [*] --> draft
    draft --> pending_approval
    pending_approval --> approved
    approved --> executing
    executing --> succeeded
    executing --> conflicted
    executing --> failed
    executing --> reconcile_required
    reconcile_required --> reconciling
    reconciling --> succeeded
    reconciling --> failed
```

## Concurrency Control

The serialization boundary is `service + environment`.

Rules:

- only one `executing` request may hold the scope lock at a time
- repeated client submission with the same idempotency key returns the existing request
- scope-level serialization applies to normal writes, repair actions, and restore actions

This avoids overlapping writes that would otherwise race across Git, native runtime APIs, and backup side effects.

## Conflict Handling

Conflicts are explicit outcomes, not hidden retries.

Primary conflict cases:

- Git HEAD changed since request creation
- Kubernetes `resourceVersion` changed
- NFS checksum changed between read and write
- Secret Manager target changed unexpectedly

Outcomes:

- `conflicted` when the request should stop and require user review
- `reconcile_required` when system convergence is still possible but must continue through repair flow

## Version Control Model

Each managed source has a `source_version` chain.

`source_version` records:

- control-plane version number
- source identifier
- native version metadata such as Git SHA or Secret Manager version
- snapshot location for recovery
- parent version
- originating `change_request`

Rules:

- every successful write creates a new `source_version`
- historical versions are immutable
- restore creates a new current version rather than reusing an old version as current

## Drift Detection

`drift_record` captures mismatches across declared, managed, and runtime state.

Representative drift types:

- `apply_lag`: declared change exists but runtime has not converged
- `live_modified`: runtime was changed outside the control plane
- `desired_missing`: declared source exists but runtime object is absent
- `orphan_secret`: secret value exists without the required declared reference
- `reference_broken`: a declared secret reference points to a missing runtime secret

Each drift record should include:

- source scope
- desired version identifier
- observed version hint
- drift type
- detection time
- current status

## Reconcile Flow

Repair is an orchestrated action, not an informal operator activity.

Rules:

- low-risk drift can reconcile automatically
- sensitive or destructive repair actions require approval
- every repair action creates a new `change_request`
- converge from declared or managed state to runtime state by default
- accepting runtime state as the new desired state requires explicit import or approval

## Rollback Model

Rollback is implemented as `operation=restore` on `change_request`.

Flow:

1. user selects a target `source_version`
2. system computes a dry-run diff from current to target
3. approval is enforced if required
4. orchestrator executes the restore through connector steps
5. a new `source_version` is written on success

Restore semantics by source type:

- Git-backed source: create a revert commit or a new commit carrying old content
- Kubernetes Secret: patch runtime state from recoverable snapshot material
- Secret Manager: create a new version carrying the old value, then update the reference if needed
- NFS file: write restored content to a temp file, then atomic rename

## Failure and Compensation

Every multi-step write must define:

- forward steps
- compensation steps
- terminal failure states

Requirements:

- partial success must be observable in step history
- no write should require an operator to guess which external steps already completed
- backup, audit, and version bookkeeping must align with final request state
- repeated retries must remain safe under the same idempotency boundary

## Connector Contracts for Change Management

Each connector should document these fields in implementation-facing docs:

- managed source
- read target
- write target
- native version primitive
- supported operations
- restore behavior
- orchestration responsibility
