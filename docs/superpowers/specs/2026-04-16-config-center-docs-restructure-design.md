# WATI Config Center Documentation Restructure Design

> Status: Proposed and approved in brainstorming
> Date: 2026-04-16
> Scope: Documentation information architecture only

## 1. Objective

Restructure the current single-file design document into a small documentation set that serves two primary audiences:

- reviewers and stakeholders who need a short, stable overview
- developers and SREs who need precise technical and operational guidance

This redesign is intentionally documentation-only. It does not change implementation behavior. It changes how requirements, architecture, change safety, security, and delivery planning are expressed and maintained.

## 2. Problem Statement

The current [docs/design.md](/Users/gx.yao/Desktop/WATI/Github/SRE/wati-config-center/docs/design.md) mixes multiple concerns in one place:

- product framing and scope
- domain model and architecture
- connector behavior
- change orchestration and rollback
- security and operational controls
- API and database details
- delivery plan

This creates three problems:

1. Reviewers cannot quickly separate stable decisions from implementation detail.
2. Developers must read unrelated sections to understand a single concern.
3. Security and SRE-critical behavior, especially secret reveal and change safety, is buried inside a broad design narrative.

## 3. Guiding Decisions

### 3.1 Product Positioning

Config Center is a configuration control plane. It does not replace Git, Kubernetes, Secret Manager, or NFS as source systems, and it does not directly perform application deployment. It is responsible for:

- unified read and search
- controlled change orchestration
- version tracking and recovery orchestration
- drift detection and convergence

### 3.2 Documentation Strategy

The new documentation set should optimize for long-term maintainability instead of preserving the current structure. Repetition should be removed. Stable concepts should live in stable documents. Fast-changing plan content should live separately from architecture.

### 3.3 Modeling Priority

The most important concepts in this system are not connectors themselves. They are:

- `change_request`
- `source_version`
- `drift_record`
- secret reveal protocol

The documentation structure must make these first-class topics.

## 4. Target Documentation Set

## 4.1 Entry Document

### `docs/design.md`

Purpose: short entry point for all readers.

Contents:

- background
- goals and non-goals
- scope boundary
- core terminology
- document map

Constraints:

- keep this short and stable
- do not place detailed API, SQL, connector workflows, or rollout steps here

## 4.2 Requirements

### `docs/design/01-requirements.md`

Purpose: explain why the project exists and what it must solve.

Contents:

- problem definition
- current configuration sources and operational pain points
- user groups and usage scenarios
- in-scope capabilities
- non-goals
- success criteria
- key business workflows

## 4.3 Architecture

### `docs/design/02-architecture.md`

Purpose: explain the system shape and technical boundaries.

Contents:

- system context
- core components and responsibilities
- connector boundaries
- read path
- write path
- external dependencies
- architecture constraints and design principles

Core architectural domains:

- Registry
- Connector Layer
- Change Orchestrator
- Version and Drift Control
- Security and Audit

## 4.4 Change Safety

### `docs/design/03-change-management.md`

Purpose: document the control-plane logic that makes configuration changes safe.

Contents:

- design goals
- `change_request` model
- concurrency control and conflict handling
- version control model
- drift detection model
- repair plan and reconcile flow
- rollback model
- failure handling and compensation rules

This is the system’s core technical document.

## 4.5 Security and Operations

### `docs/design/04-security-and-operations.md`

Purpose: document security-sensitive and SRE-sensitive behavior.

Contents:

- authentication and identity
- RBAC and permission boundary
- secret reveal protocol
- approval workflow
- audit and logging redaction
- backup and restore controls
- operational indicators and alerts
- IAM and least privilege

This document is the primary home for the current review finding about secret reveal.

## 4.6 API and Data Model

### `docs/design/05-api-and-data-model.md`

Purpose: define the external interface and persistent model.

Contents:

- domain objects
- object relationships
- external API
- state machines
- database schema
- indexing and consistency constraints

## 4.7 Delivery Plan

### `docs/design/06-delivery-plan.md`

Purpose: separate project execution planning from design truth.

Contents:

- delivery scope
- milestones
- dependencies and prerequisites
- risks and mitigations
- migration strategy
- open questions

## 5. Content Migration Rules

The restructure is not a direct copy-and-paste exercise. It must rewrite and relocate content using these rules:

1. Goals, scope, and non-goals appear only in the entry document and requirements.
2. Terminology should be defined once, then referenced elsewhere.
3. Connector sections should describe boundaries and capabilities, not own cross-cutting orchestration logic.
4. Version control, rollback, drift detection, and change orchestration should live together in change management.
5. Authentication, RBAC, reveal, approval, audit, backup, and restore should live together in security and operations.
6. API lists and SQL should be isolated in the interface and data model document.
7. Delivery phases should not remain in the architectural documents.

## 6. Required Rewrites

These areas must be rewritten, not merely moved.

### 6.1 Control Plane Definition

The documentation must explicitly define Config Center as a control plane, not as a passive aggregator and not as a deployment system.

### 6.2 State Layers

The design should distinguish:

- declared state
- managed state
- runtime state

This separation is required to make drift, rollback, and reconcile semantics unambiguous.

### 6.3 Connector Contracts

Each connector should be described using a consistent template:

- managed source
- read target
- write target
- native version primitive
- supported operations
- orchestration responsibility

### 6.4 Secret Reveal Protocol

The current design wording is too weak. The rewritten design must define reveal as a protocol, not as a permission note.

Required protocol rules:

- reveal must use a dedicated endpoint or flow
- reveal must issue a single-use server-side token with explicit TTL
- responses must include `Cache-Control: no-store`
- frontend reveal output must remain in memory only
- access log, tracing, metrics, and audit records must redact secret values
- high-sensitivity environments may require step-up authentication or second approval

### 6.5 Domain Objects

`change_request`, `source_version`, and `drift_record` must be documented as formal domain objects with lifecycle and invariants, not just prose descriptions.

## 7. Recommended Rewrite Order

1. Rewrite `docs/design.md` into a short index.
2. Write `01-requirements.md`.
3. Write `02-architecture.md`.
4. Write `03-change-management.md`.
5. Write `04-security-and-operations.md`.
6. Write `05-api-and-data-model.md`.
7. Write `06-delivery-plan.md`.

This order ensures the stable framing is set before detailed interface and storage documents are rewritten.

## 8. Acceptance Criteria

The restructure is complete when:

- `docs/design.md` becomes a concise entry page
- all cross-cutting change safety content is consolidated in `03-change-management.md`
- the secret reveal review finding is addressed in `04-security-and-operations.md`
- implementation details no longer leak into requirements or overview documents
- each document can be read independently for its intended audience

## 9. Out of Scope

This spec does not authorize:

- implementation changes in application code
- API behavior changes
- database migration changes
- connector rewrites
- secret reveal implementation changes

Those belong to a later implementation planning step after the documentation structure is approved.
