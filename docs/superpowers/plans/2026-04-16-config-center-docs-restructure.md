# Config Center Docs Restructure Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Replace the current monolithic design document with a maintainable documentation set consisting of a short overview and focused technical documents.

**Architecture:** Keep `docs/design.md` as the stable entry point, then move detailed content into topic-specific documents under `docs/design/`. Rewrite content around control-plane boundaries, change safety, and security protocols instead of mechanically copying sections.

**Tech Stack:** Markdown, Mermaid, ripgrep, sed, shell validation commands

---

### Task 1: Verify Workspace and Create the Target Doc Set

**Files:**
- Create: `docs/design/01-requirements.md`
- Create: `docs/design/02-architecture.md`
- Create: `docs/design/03-change-management.md`
- Create: `docs/design/04-security-and-operations.md`
- Create: `docs/design/05-api-and-data-model.md`
- Create: `docs/design/06-delivery-plan.md`
- Modify: `docs/design.md`

- [ ] **Step 1: Verify current workspace assumptions**

Run:

```bash
pwd
find docs -maxdepth 2 -type f | sort
git rev-parse --show-toplevel
```

Expected:
- `pwd` returns `/Users/gx.yao/Desktop/WATI/Github/SRE/wati-config-center`
- `docs/design.md` exists
- `git rev-parse --show-toplevel` currently fails because this workspace is not a git repository

- [ ] **Step 2: Create the target directory if needed**

Run:

```bash
mkdir -p docs/design
find docs -maxdepth 2 -type d | sort
```

Expected:
- `docs/design` exists exactly once

- [ ] **Step 3: Write the overview skeleton into `docs/design.md`**

Replace the existing file with this structure:

```md
# WATI Config Center Design

> Version: v4.0
> Status: Draft

## Background

WATI service configuration is currently distributed across Git, Kubernetes, NFS, and Secret Manager. Config Center exists to provide a single control plane for reading, controlled change orchestration, version tracking, drift convergence, and recovery orchestration.

## Goals

- Provide a single view across configuration sources
- Apply controlled changes with auditability and rollback support
- Track source versions and drift across declared, managed, and runtime state
- Centralize security-sensitive access and operational controls

## Non-Goals

- Replace Git, Kubernetes, Secret Manager, or NFS as source systems
- Act as a deployment system
- Store plaintext configuration values in PostgreSQL

## Scope Boundary

Config Center is a control plane. It reads from and writes to source systems through connectors, but the source systems remain authoritative for their own native state.

## Core Terms

- `service`
- `environment`
- `source`
- `item`
- `change_request`
- `source_version`
- `drift_record`

## Document Map

- [Requirements](./design/01-requirements.md)
- [Architecture](./design/02-architecture.md)
- [Change Management](./design/03-change-management.md)
- [Security and Operations](./design/04-security-and-operations.md)
- [API and Data Model](./design/05-api-and-data-model.md)
- [Delivery Plan](./design/06-delivery-plan.md)
```

- [ ] **Step 4: Validate the overview file shape**

Run:

```bash
rg -n '^## ' docs/design.md
test -f docs/design.md && echo OK
```

Expected:
- exactly 6 top-level sections under the title
- `OK`

- [ ] **Step 5: Commit**

Current workspace is not a git repository. Do not invent a commit. If this content is moved into a real repo later, use:

```bash
git add docs/design.md docs/design
git commit -m "docs: scaffold config center design doc set"
```

Expected:
- skip in current workspace

### Task 2: Write the Requirements Document

**Files:**
- Create: `docs/design/01-requirements.md`
- Reference: `docs/design.md`
- Reference: `docs/slack-config-request-analysis.md`

- [ ] **Step 1: Write the requirements document skeleton**

Create `docs/design/01-requirements.md` with this structure:

```md
# Config Center Requirements

## Problem Definition

WATI configuration is fragmented across multiple storage and runtime systems. Operators lack a unified view, consistent change workflow, centralized auditability, and reliable recovery semantics.

## Current Sources and Pain Points

| Platform | Source | Pain Point |
|----------|--------|------------|
| GKE | Helm values / ConfigMap | Git state and runtime state can diverge |
| GKE | Kubernetes Secret | Sensitive values lack consistent approval and reveal protocol |
| GKE | Filestore NFS | Files are mutable without centralized version tracking |
| Cloud Run | Terragrunt config JSON | Declared state is separate from secret value storage |
| Cloud Run | Secret Manager | Reference changes and value changes are split across systems |

## Users

- SRE
- service owners
- team leads
- CI or automation actors

## In-Scope Capabilities

- unified read and search
- controlled write orchestration
- source version tracking
- drift detection and reconcile planning
- controlled rollback orchestration

## Non-Goals

- deployment orchestration
- replacing source systems
- arbitrary free-form config editing outside managed sources

## Success Criteria

- reviewers can understand scope without reading implementation details
- engineers can find a single source of truth per topic
- change safety and secret reveal behavior are documented as explicit protocols

## Key Business Workflows

- view config by service and environment
- create or update non-sensitive config
- create or update sensitive config
- inspect drift and choose repair action
- restore a source to a previous version
```

- [ ] **Step 2: Validate document completeness**

Run:

```bash
rg -n '^## ' docs/design/01-requirements.md
rg -n 'TODO|TBD|placeholder' docs/design/01-requirements.md
```

Expected:
- 7 section headers found
- second command returns no matches

- [ ] **Step 3: Commit**

If running in a real git repository:

```bash
git add docs/design/01-requirements.md
git commit -m "docs: add config center requirements"
```

Expected:
- skip in current workspace because git is unavailable

### Task 3: Write the Architecture Document

**Files:**
- Create: `docs/design/02-architecture.md`
- Reference: `docs/architecture.excalidraw`
- Reference: `docs/design.md`

- [ ] **Step 1: Write the architecture document**

Create `docs/design/02-architecture.md` with this structure:

```md
# Config Center Architecture

## System Context

Config Center sits between clients and external configuration systems. It provides a single API surface and delegates source-specific work to connectors.

## Core Components

- API Server
- Registry
- Connector Layer
- Change Orchestrator
- Version and Drift Control
- Security and Audit
- Backup Worker

## Connector Boundary

Each connector is responsible for source-specific read and write translation only. Cross-source orchestration, retries, rollback decisions, and drift policy do not belong inside connectors.

## Read Path

1. Client requests config by service and environment
2. API resolves registered sources
3. Connectors read native state
4. API classifies sensitivity and redacts values as required
5. Response is assembled into a unified view

## Write Path

1. Client submits a change request
2. Orchestrator locks the service and environment scope
3. Expected revision is checked
4. Connector steps execute in order
5. Resulting version state is recorded

## External Dependencies

- GitHub
- Kubernetes API
- Filestore NFS
- GCP Secret Manager
- GCS
- Cloud SQL
- KMS

## Design Principles

- source systems remain authoritative for native state
- control-plane behavior is explicit and auditable
- cross-cutting logic is centralized
- runtime drift is detected and handled through managed workflows
```

- [ ] **Step 2: Add one context diagram**

Append this Mermaid block under `## System Context`:

```md
```mermaid
graph TB
    Client[Client] --> API[Config Center API]
    API --> Registry[Registry]
    API --> Orch[Change Orchestrator]
    API --> Drift[Version and Drift Control]
    API --> Connectors[Connector Layer]
    Connectors --> Git[GitHub]
    Connectors --> K8s[Kubernetes]
    Connectors --> NFS[Filestore NFS]
    Connectors --> SM[Secret Manager]
```
```

- [ ] **Step 3: Validate headings and diagram presence**

Run:

```bash
rg -n '^## ' docs/design/02-architecture.md
rg -n '^```mermaid' docs/design/02-architecture.md
```

Expected:
- 7 section headers found
- 1 Mermaid block found

- [ ] **Step 4: Commit**

If running in a real git repository:

```bash
git add docs/design/02-architecture.md
git commit -m "docs: add config center architecture"
```

Expected:
- skip in current workspace because git is unavailable

### Task 4: Write the Change Management Document

**Files:**
- Create: `docs/design/03-change-management.md`
- Reference: `docs/design.md`

- [ ] **Step 1: Write the change management document**

Create `docs/design/03-change-management.md` with this structure:

```md
# Config Center Change Management

## Design Goals

- prevent concurrent conflicting writes
- make failure states explicit
- produce a durable version chain
- support drift convergence and controlled rollback

## Change Request Model

`change_request` is the only entry point for writes. It records actor, target scope, intended operation, expected revision, execution status, and step history.

## Concurrency Control

The serialization boundary is `service + environment`. Only one executing request may hold the lock for a given boundary at a time.

## Conflict Handling

- duplicate idempotency key returns the existing request
- Git HEAD mismatch returns `conflicted`
- native revision mismatch returns `conflicted` or `reconcile_required`

## Version Control Model

Each successful write advances a `source_version` chain. Native version identifiers are recorded alongside the control-plane version record.

## Drift Detection

Drift is evaluated across declared state, managed state, and runtime state.

## Reconcile Flow

Low-risk drift may reconcile automatically. Sensitive or destructive repair actions require explicit approval.

## Rollback Model

Rollback is implemented as a new `change_request` with `operation=restore`. It restores a prior state by creating a new current version, not by mutating history.

## Failure and Compensation

Every multi-step write must define forward steps and compensation steps. Partial success must never require manual guesswork to determine system state.
```

- [ ] **Step 2: Add lifecycle state machine**

Append this Mermaid block under `## Change Request Model`:

```md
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
```

- [ ] **Step 3: Validate that rollback and drift are both covered**

Run:

```bash
rg -n 'Rollback Model|Drift Detection|Reconcile Flow' docs/design/03-change-management.md
```

Expected:
- all three headings are found

- [ ] **Step 4: Commit**

If running in a real git repository:

```bash
git add docs/design/03-change-management.md
git commit -m "docs: add change management design"
```

Expected:
- skip in current workspace because git is unavailable

### Task 5: Write the Security and Operations Document

**Files:**
- Create: `docs/design/04-security-and-operations.md`
- Reference: `docs/design.md`

- [ ] **Step 1: Write the security and operations document**

Create `docs/design/04-security-and-operations.md` with this structure:

```md
# Config Center Security and Operations

## Authentication and Identity

- Google OAuth for interactive users
- API keys for automation
- separate runtime identities for API, backup, and break-glass operations

## RBAC Boundary

Permissions are scoped by `service + environment`.

## Secret Reveal Protocol

Secret reveal must not be treated as a normal read. Reveal requires a dedicated flow with explicit authorization and audit.

### Required Reveal Controls

- issue a single-use server-side reveal token
- enforce explicit TTL on the server
- require `Cache-Control: no-store`
- keep plaintext only in memory on the client
- redact values from logs, traces, and metrics
- require step-up authentication or extra approval for high-sensitivity environments

## Approval Workflow

Approval applies to sensitive reads, sensitive writes, and high-risk restore or reconcile actions.

## Audit and Redaction

Audit records must include actor, action, target, and approval context, but never secret values.

## Backup and Restore Controls

Backups preserve recoverable material. Restore execution remains a controlled workflow through change management.

## Operational Indicators

- change request success rate
- drift scan freshness
- restore job success rate
- reveal request volume by environment

## IAM and Least Privilege

Runtime roles must be split by responsibility and reduced to the minimum required permissions.
```

- [ ] **Step 2: Validate that the review finding is addressed explicitly**

Run:

```bash
rg -n 'Secret Reveal Protocol|single-use|no-store|redact values' docs/design/04-security-and-operations.md
```

Expected:
- all required controls are present

- [ ] **Step 3: Commit**

If running in a real git repository:

```bash
git add docs/design/04-security-and-operations.md
git commit -m "docs: add security and operations design"
```

Expected:
- skip in current workspace because git is unavailable

### Task 6: Write the API and Data Model Document

**Files:**
- Create: `docs/design/05-api-and-data-model.md`
- Reference: `docs/design.md`

- [ ] **Step 1: Write the API and data model document**

Create `docs/design/05-api-and-data-model.md` with this structure:

```md
# Config Center API and Data Model

## Domain Objects

- service
- environment
- source
- item
- change_request
- source_version
- drift_record
- restore_job

## Object Relationships

- a service has many environments
- an environment has many sources
- a source has many source versions
- a change request may advance one or more source versions
- a drift record may reference a repair change request

## External API

### Read APIs

- `GET /services`
- `GET /services/:svc/envs/:env`
- `GET /services/:svc/envs/:env/configs/:type/:key`

### Change APIs

- `POST /change-requests`
- `GET /change-requests/:id`
- `POST /change-requests/:id/retry`

### Drift APIs

- `GET /drifts`
- `POST /drifts/scan`
- `POST /drifts/:id/reconcile`

### Version APIs

- `GET /sources/:sourceId/versions`
- `GET /sources/:sourceId/versions/:versionId`
- `GET /sources/:sourceId/diff`
- `POST /sources/:sourceId/versions/:versionId/restore`
- `GET /restore-jobs/:id`

## State Machines

- `change_request`
- `restore_job`
- `drift_record`

## Database Model

Describe these tables:

- `services`
- `users`
- `api_keys`
- `audit_logs`
- `change_requests`
- `source_versions`
- `restore_jobs`
- `drift_records`
- `config_changes`
- `snapshots`

## Consistency Constraints

- only one active execution lock per `service + environment`
- `source_version.version_no` must be monotonic per source
- restore always creates a new current version
- audit records never store plaintext values
```

- [ ] **Step 2: Add a relationship diagram**

Append this Mermaid block under `## Object Relationships`:

```md
```mermaid
graph LR
    Service --> Environment
    Environment --> Source
    Source --> SourceVersion
    ChangeRequest --> SourceVersion
    DriftRecord --> ChangeRequest
    RestoreJob --> ChangeRequest
```
```

- [ ] **Step 3: Validate required domain objects**

Run:

```bash
rg -n 'change_request|source_version|drift_record|restore_job' docs/design/05-api-and-data-model.md
```

Expected:
- all four objects are found in the document

- [ ] **Step 4: Commit**

If running in a real git repository:

```bash
git add docs/design/05-api-and-data-model.md
git commit -m "docs: add api and data model design"
```

Expected:
- skip in current workspace because git is unavailable

### Task 7: Write the Delivery Plan Document

**Files:**
- Create: `docs/design/06-delivery-plan.md`
- Reference: `docs/design.md`

- [ ] **Step 1: Write the delivery plan document**

Create `docs/design/06-delivery-plan.md` with this structure:

```md
# Config Center Delivery Plan

## Delivery Scope

This plan covers the documentation restructure only.

## Milestones

1. rewrite overview
2. write requirements
3. write architecture
4. write change management
5. write security and operations
6. write API and data model
7. write delivery plan
8. run consistency review

## Dependencies

- access to the current design document
- access to existing analysis notes

## Risks

- accidentally preserving duplicated content
- leaving security-sensitive behavior underspecified
- mixing delivery sequencing back into architecture docs

## Mitigations

- enforce one topic per document
- treat secret reveal as a protocol
- review links and headings after rewrite

## Migration Strategy

- replace the current monolithic file with a short index
- create topic documents
- remove duplicated sections from the old document rather than maintaining both copies

## Open Questions

- whether `docs/architecture.excalidraw` should remain the source for architecture diagrams
- whether an ADR set should later supplement the design docs
```

- [ ] **Step 2: Validate plan is documentation-only**

Run:

```bash
rg -n 'implementation code|database migration|API behavior changes' docs/design/06-delivery-plan.md
```

Expected:
- no matches

- [ ] **Step 3: Commit**

If running in a real git repository:

```bash
git add docs/design/06-delivery-plan.md
git commit -m "docs: add documentation delivery plan"
```

Expected:
- skip in current workspace because git is unavailable

### Task 8: Run a Full Documentation Consistency Pass

**Files:**
- Modify: `docs/design.md`
- Modify: `docs/design/01-requirements.md`
- Modify: `docs/design/02-architecture.md`
- Modify: `docs/design/03-change-management.md`
- Modify: `docs/design/04-security-and-operations.md`
- Modify: `docs/design/05-api-and-data-model.md`
- Modify: `docs/design/06-delivery-plan.md`

- [ ] **Step 1: Verify all linked files exist**

Run:

```bash
for f in \
  docs/design.md \
  docs/design/01-requirements.md \
  docs/design/02-architecture.md \
  docs/design/03-change-management.md \
  docs/design/04-security-and-operations.md \
  docs/design/05-api-and-data-model.md \
  docs/design/06-delivery-plan.md; do
  test -f "$f" && echo "OK $f" || echo "MISSING $f"
done
```

Expected:
- every line starts with `OK`

- [ ] **Step 2: Scan for placeholders and duplicated legacy section titles**

Run:

```bash
rg -n 'TODO|TBD|placeholder|## 8\\.3 数据库|## 7\\. API 设计|## 9\\. 开发计划' docs/design.md docs/design/*.md
```

Expected:
- no matches

- [ ] **Step 3: Verify document map links from the overview**

Run:

```bash
rg -n '\\[.*\\]\\(\\./design/' docs/design.md
```

Expected:
- 6 links, one for each topic document

- [ ] **Step 4: Perform a readability pass**

Manually check:

```text
- `docs/design.md` is under roughly 120 lines
- each topic document answers one primary question
- no topic document repeats the project goals section verbatim
- secret reveal is specified only in security and operations
- change_request / source_version / drift_record are treated as first-class models
```

- [ ] **Step 5: Commit**

If running in a real git repository:

```bash
git add docs/design.md docs/design
git commit -m "docs: complete config center design restructure"
```

Expected:
- skip in current workspace because git is unavailable

## Self-Review

### Spec Coverage

- overview entry page: covered by Task 1
- requirements split: covered by Task 2
- architecture split: covered by Task 3
- change safety and rollback split: covered by Task 4
- secret reveal and operational controls: covered by Task 5
- API and data model isolation: covered by Task 6
- delivery plan isolation: covered by Task 7
- final consistency and placeholder scan: covered by Task 8

### Placeholder Scan

The plan avoids `TODO`, `TBD`, and undefined “implement later” instructions. Validation commands and markdown skeletons are explicit.

### Type Consistency

The plan uses a consistent object vocabulary across all tasks:

- `change_request`
- `source_version`
- `drift_record`
- `restore_job`

