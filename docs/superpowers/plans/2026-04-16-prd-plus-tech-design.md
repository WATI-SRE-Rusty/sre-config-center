# PRD Plus Technical Design Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Keep `docs/prd.md` as the product-facing document and add `docs/tech-design.md` as the single engineering design document for developers and SREs.

**Architecture:** Maintain a two-document model. The PRD stays product-first and only carries product-level principles. The new technical design document carries architecture, domain model, change safety, security design, operations and recovery design, API groupings, and storage principles without introducing code-level implementation detail.

**Tech Stack:** Markdown, Mermaid, ripgrep, shell validation commands, git

---

### Task 1: Verify Current Documentation Baseline

**Files:**
- Inspect: `docs/prd.md`
- Inspect: `docs/superpowers/specs/2026-04-16-prd-plus-tech-design-design.md`

- [ ] **Step 1: Verify branch and working tree**

Run:

```bash
git branch --show-current
git status --short
```

Expected:
- branch is the intended working branch
- working tree is clean before edits begin

- [ ] **Step 2: Capture current docs inventory**

Run:

```bash
find docs -maxdepth 3 -type f | sort
```

Expected:
- output includes `docs/prd.md`
- output includes `docs/superpowers/specs/2026-04-16-prd-plus-tech-design-design.md`
- output does not include the old `docs/design/` tree

- [ ] **Step 3: Commit**

No commit in this task.

### Task 2: Trim the PRD So It Stays Product-First

**Files:**
- Modify: `docs/prd.md`

- [ ] **Step 1: Replace `docs/prd.md` with the revised product-first version**

Write this exact content:

```md
# WATI Config Center PRD

> Version: v1.1
> Date: 2026-04-16
> Status: Draft

## 1. Product Background

WATI service configuration is currently distributed across several systems, including Git-managed files, Kubernetes resources, Filestore NFS files, and GCP Secret Manager. This fragmentation makes it difficult for teams to answer basic operational questions consistently:

- what configuration is currently in effect for a service and environment
- who changed it
- whether runtime state matches declared state
- how to recover safely from a bad change

Config Center exists to solve this as a single control-plane product for configuration visibility, controlled changes, version tracking, drift handling, and recovery support.

## 2. Product Goals

- Provide a unified view of managed configuration across services and environments
- Make configuration changes controlled, auditable, and recoverable
- Track version history for managed sources
- Detect and handle drift between declared and runtime state
- Support safe rollback through a controlled restore workflow
- Centralize sensitive access controls, approval, and auditability

## 3. Non-Goals

Config Center does not aim to:

- replace Git, Kubernetes, Secret Manager, or NFS as source systems
- act as a deployment or rollout system
- become a free-form configuration editor for unmanaged sources
- store plaintext configuration values in PostgreSQL

## 4. Users and Use Cases

### SRE

Needs a safe way to inspect configuration state, understand drift, approve or execute sensitive operations, and recover from bad changes.

### Service Owner

Needs to view and update configuration for owned services without manually navigating multiple systems.

### Team Lead

Needs to review or approve sensitive access and sensitive changes for owned services.

### CI / Automation Actor

Needs a controlled machine interface for approved, auditable configuration workflows.

## 5. Core Capabilities

### Unified Configuration View

Users can inspect managed configuration by `service + environment` through one product surface instead of manually traversing multiple systems.

### Configuration Change Workflow

All supported changes are submitted through a controlled workflow rather than direct unmanaged edits through the product.

### Secret Management Workflow

Sensitive values are handled with stricter access control, approval, and audit requirements than non-sensitive configuration.

### Version History and Rollback

Managed sources maintain usable version history, and rollback is supported as a controlled restore action.

### Drift Detection and Repair

The product exposes mismatches between expected and live state and supports repair workflows.

### Audit and Approval

Sensitive reads, sensitive writes, and high-risk repair or restore actions are reviewable and auditable.

## 6. Key Workflows

### View Configuration

The user selects a service and environment and receives a unified configuration view with sensitivity-aware redaction.

### Update Non-Sensitive Configuration

The user submits a controlled change to a managed configuration source. The product validates scope, executes the change safely, and records history.

### Update Sensitive Configuration

The user submits a secret-related change. The product enforces the appropriate approval and audit path, then applies the change through the managed source workflow.

### Reveal Secret

The user initiates a dedicated secret reveal flow rather than relying on normal read APIs.

### Resolve Drift

The user inspects detected drift, understands the affected source and state mismatch, and chooses an allowed repair path.

### Initiate Rollback

The user selects a prior version and initiates a controlled restore workflow that creates a new current version.

## 7. Product Rules

The product follows a few non-negotiable control principles:

- all changes go through a controlled workflow
- source systems remain authoritative for native state
- rollback is a controlled restore action
- sensitive access follows a dedicated governance path

The detailed technical mechanics for these rules live in `docs/tech-design.md`.

## 8. Security and Compliance Requirements

Sensitive access must follow stricter requirements than normal product reads.

### Secret Reveal Requirements

- reveal must use a dedicated flow
- reveal access must be explicitly authorized
- reveal access must be time-bound
- reveal responses must not be cacheable
- plaintext must not be persisted client-side
- observability and audit data must not expose secret values

### Audit Requirements

- all sensitive access must be attributable to an actor
- sensitive operations must be reviewable after the fact
- auditability must exist without storing plaintext secret values in metadata storage

## 9. Success Criteria

This product is successful when:

- users can find configuration faster and with less manual cross-system lookup
- changes are auditable and understandable after execution
- rollback is available as a standard workflow
- drift is visible and actionable
- sensitive access is controlled, reviewable, and safer than current ad hoc practices

## 10. Scope Boundary and Future Evolution

Current scope is limited to managed configuration visibility, controlled changes, version-aware recovery, drift handling, and sensitive access control.

Possible future evolution may include:

- richer user experience around approvals and review
- deeper integrations with deployment or release systems
- additional source types

Those future directions are intentionally out of scope for this PRD unless explicitly added in a later revision.
```

- [ ] **Step 2: Validate that the PRD remains product-first**

Run:

```bash
rg -n '^## ' docs/prd.md
rg -n 'expected revision|idempotency|source_version|drift_record|restore_job' docs/prd.md
```

Expected:
- first command returns exactly 10 top-level sections
- second command returns no matches

- [ ] **Step 3: Commit**

Do not commit yet. The technical design document must be added first.

### Task 3: Create the Technical Design Document

**Files:**
- Create: `docs/tech-design.md`

- [ ] **Step 1: Create `docs/tech-design.md`**

Write this exact content:

```md
# WATI Config Center Technical Design

> Version: v1.0
> Date: 2026-04-16
> Status: Draft
> Audience: Developers and SRE

## 1. Technical Design Goals

This document defines the engineering design for WATI Config Center. It exists to describe system boundaries, control-plane rules, change safety, recovery semantics, and the storage and interface model without describing code-level implementation.

## 2. System Positioning and Boundary

Config Center is a configuration control plane.

It is:

- a unified surface for read access, controlled changes, version tracking, drift handling, and restore orchestration
- a product that coordinates managed configuration across multiple source systems

It is not:

- a replacement for Git, Kubernetes, Secret Manager, or NFS
- a deployment system
- a code structure or implementation document

Source systems remain authoritative for their native state. Config Center adds coordination, safety, and auditability on top of them.

## 3. System Architecture

The system is composed of the following major logical components:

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

### 3.1 API and UI Surface

Provides the user-facing and automation-facing control surface. It does not own source-specific business logic.

### 3.2 Registry

Resolves services, environments, and source registrations so the rest of the control plane can operate on normalized identifiers.

### 3.3 Connector Layer

Translates control-plane operations into source-specific reads and writes. Connectors are adapters, not owners of control policy.

### 3.4 Change Orchestrator

Owns the lifecycle of controlled writes. It is responsible for sequencing, serialization, and resolving whether a change is complete, conflicted, failed, or requires reconciliation.

### 3.5 Version and Drift Control

Owns version-chain semantics and drift records. It answers what changed, what version is current, what is out of sync, and what repair path is available.

### 3.6 Security and Audit

Owns authorization boundaries, approval integration, secret reveal governance, and auditability constraints.

### 3.7 Backup and Restore Support

Owns recoverable material needed for restore semantics, but does not bypass the change orchestrator.

## 4. Configuration Domain Model

The system uses the following core objects.

### 4.1 `service`

A deployable unit or monolithic chart unit whose configuration is managed by the control plane.

### 4.2 `environment`

A target context such as `mt-prod` or `prod` used to scope reads, writes, drift inspection, and restore actions.

### 4.3 `source`

A managed configuration source such as a Git-backed file, a Secret, or an NFS-backed file.

### 4.4 `item`

A single key-value entry or equivalent leaf-level configuration unit inside a source.

### 4.5 `change_request`

The only valid write entry point. It captures actor, scope, intent, safety context, execution status, and step history.

### 4.6 `source_version`

The version-chain object for a managed source. It represents the control-plane notion of a durable source version, independent of any single native system’s version primitive.

### 4.7 `drift_record`

A record describing a mismatch between expected and observed state and the repair context around it.

### 4.8 `restore_job`

A tracked restore action that applies a prior source version as a new controlled current state.

## 5. Key Flows

## 5.1 Read Path

1. Client selects `service + environment`
2. Registry resolves relevant managed sources
3. Connectors read native state
4. Security rules determine redaction behavior
5. Unified response is assembled

## 5.2 Write Path

1. Client submits a change
2. Control plane creates a `change_request`
3. Scope serialization is enforced
4. Revision and safety checks run
5. Connectors apply source-specific steps
6. Version and audit state is updated

## 5.3 Secret Reveal Path

1. Client initiates a dedicated reveal flow
2. Authorization and approval are evaluated
3. Reveal constraints are enforced
4. Plaintext is returned only through the governed reveal path
5. Audit and observability remain redacted

## 5.4 Drift Detect and Reconcile Path

1. Control plane evaluates expected versus observed state
2. A `drift_record` is produced when mismatch is detected
3. Repair options are surfaced
4. Repair runs as a controlled workflow rather than an ad hoc action

## 5.5 Rollback Path

1. User selects a prior `source_version`
2. Restore request is evaluated through control rules
3. Restore runs as a new controlled action
4. A new current version is created on success

## 6. Change Safety Design

This is the most important control-plane section in the system.

### 6.1 Concurrency Boundary

Changes are serialized by `service + environment`. The system must prevent overlapping writes in the same operational scope.

### 6.2 Idempotency

The control plane must safely recognize repeated change submissions and avoid duplicate effects for the same intended action.

### 6.3 Expected Revision Checking

Before applying a change, the system must confirm that the targeted source is still in the expected state. This prevents stale updates from silently overwriting newer reality.

### 6.4 Conflict Handling

When the expected state and observed state differ at execution time, the change must transition into an explicit conflict or reconcile-needed outcome rather than silently proceeding.

### 6.5 Compensation

Multi-step changes must be reasoned about as recoverable workflows. The system must track enough state to determine whether a partially applied change can continue, must be compensated, or must be reviewed by an operator.

### 6.6 Rollback Semantics

Rollback is not a pointer reset. It is a new controlled action that restores a prior version as a new current state.

## 7. Security and Compliance Design

## 7.1 Authentication and RBAC Boundary

The system must distinguish interactive users, automation actors, and privileged operators. Authorization is scoped by `service + environment`.

## 7.2 Approval Integration

Sensitive actions must support integration with an approval system while preserving internal traceability of who requested, approved, and executed the action.

## 7.3 Secret Reveal Protocol

Secret reveal is a dedicated governed protocol, not a normal read.

Required properties:

- explicit authorization
- time-bounded access
- single-use controls where applicable
- no cacheable plaintext response
- no client-side persistence of plaintext
- full observability and audit redaction

## 7.4 Audit, Log, Trace, and Metric Redaction

The control plane must preserve traceability without leaking plaintext secret material into logs, traces, metrics, or metadata records.

## 7.5 Least Privilege

Privileges should be split and minimized according to system role. The control plane must not require broad unnecessary access in order to perform routine operations.

## 8. Operations and Recovery Design

## 8.1 Backup Material

The system must preserve sufficient recoverable material to support restore semantics and history inspection.

## 8.2 Restore Semantics

Restore must be available as a controlled workflow. It must not bypass policy, audit, or orchestration semantics.

## 8.3 Drift Classes

Drift handling should distinguish different mismatch types, such as:

- expected state not yet applied
- live state modified outside control
- missing required runtime object
- broken secret reference

## 8.4 Repair Planning

Repair must be treated as a governed workflow with explicit operator understanding of the mismatch and intended correction.

## 8.5 Operational Signals

The system should expose engineering-facing control indicators such as:

- write success and conflict rate
- drift visibility and repair volume
- restore usage and restore outcome
- sensitive access activity

## 9. Appendix: API Logical Groups

This document does not define full endpoint signatures, but the API surface should be understood in logical groups:

- read APIs
- change APIs
- reveal APIs
- drift APIs
- version and restore APIs

## 10. Appendix: Data and Storage Model

The system needs persistent state for:

- source registration
- user and access metadata
- controlled change records
- version chains
- drift records
- restore jobs
- audit records
- backup or snapshot references

Storage principles:

- persist what is needed for coordination, auditability, and recovery
- keep version-chain semantics explicit
- keep auditability explicit
- avoid plaintext secret values in metadata storage

## 11. Non-Goals and Implementation Leave-Behind

This document does not define:

- code structure
- package layout
- migration syntax
- handler signatures
- test layout
- implementation task breakdown

Those belong in implementation planning, not in this technical design.
```

- [ ] **Step 2: Validate headings and appendix coverage**

Run:

```bash
rg -n '^## ' docs/tech-design.md
rg -n 'change_request|source_version|drift_record|restore_job|Secret Reveal Protocol|API Logical Groups|Data and Storage Model' docs/tech-design.md
```

Expected:
- first command returns exactly 11 top-level sections
- second command returns matches for all required terms

- [ ] **Step 3: Commit**

Do not commit yet. Run final boundary validation first.

### Task 4: Validate the Two-Document Model and Commit

**Files:**
- Verify: `docs/prd.md`
- Verify: `docs/tech-design.md`

- [ ] **Step 1: Verify docs inventory**

Run:

```bash
find docs -maxdepth 3 -type f | sort
```

Expected:
- output includes `docs/prd.md`
- output includes `docs/tech-design.md`
- output includes `docs/superpowers/specs/2026-04-16-prd-plus-tech-design-design.md`
- output does not include `docs/design/`

- [ ] **Step 2: Verify PRD no longer carries detailed engineering mechanisms**

Run:

```bash
rg -n 'expected revision|idempotency|source_version|drift_record|restore_job|compensation' docs/prd.md
```

Expected:
- no matches

- [ ] **Step 3: Verify technical design contains the required engineering content**

Run:

```bash
rg -n 'Change Safety Design|Security and Compliance Design|Operations and Recovery Design|API Logical Groups|Data and Storage Model' docs/tech-design.md
```

Expected:
- matches for all five section names

- [ ] **Step 4: Verify no placeholders remain**

Run:

```bash
rg -n 'TODO|TBD|placeholder' docs/prd.md docs/tech-design.md
```

Expected:
- no matches

- [ ] **Step 5: Review docs-only diff**

Run:

```bash
git diff -- docs | sed -n '1,260p'
```

Expected:
- changes are limited to `docs/prd.md` and `docs/tech-design.md`

- [ ] **Step 6: Commit**

Run:

```bash
git add docs/prd.md docs/tech-design.md
git commit -m "docs: add technical design alongside prd"
```

Expected:
- commit succeeds

## Self-Review

### Spec Coverage

- preserve PRD: covered by Task 2
- add a single engineering design doc: covered by Task 3
- avoid restoring multi-document tree: covered by Task 4 inventory checks
- maintain PRD/tech-design boundary: covered by Task 2 and Task 4

### Placeholder Scan

The plan contains no unfinished execution placeholders. All file paths, markdown content, commands, and expected outputs are explicit.

### Type Consistency

The plan consistently uses:

- `docs/prd.md`
- `docs/tech-design.md`
- `change_request`
- `source_version`
- `drift_record`
- `restore_job`

