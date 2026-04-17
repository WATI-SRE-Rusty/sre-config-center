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
- Let users manage only imported, already-existing configuration sources
- Show service-relevant configuration sections instead of forcing users to inspect full native resources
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

Users can inspect managed configuration by `service + environment` through one product surface instead of manually traversing multiple systems. The product may provide key search and quick navigation, but the main view stays focused on the service and environment being managed.

### Configuration Change Workflow

All supported changes are submitted through a controlled workflow rather than direct unmanaged edits through the product. Users update the relevant configuration for a source through that workflow, not item-level changes across different source styles.

### Secret Management Workflow

Sensitive values are handled with stricter access control, approval, and audit requirements than non-sensitive configuration. Secret references and secret values can follow separate product flows when the source distinguishes them.

### Version History and Rollback

Managed sources maintain usable version history, and rollback is supported as a controlled restore action from an earlier saved state or backup.

### Drift Detection and Repair

The product exposes mismatches between expected and live state and supports repair workflows.

### Audit and Approval

Sensitive reads, sensitive writes, and high-risk repair or restore actions are reviewable and auditable.

## 6. Key Workflows

### View Configuration

The user selects a service and environment and receives a unified view of managed sections, with sensitivity-aware rendering and source-level drill-down.

### Update Configuration

The user updates the source through the product’s standard change flow, reviewing the change before submission.

### Update Sensitive Configuration

The user submits a secret-related change. The product enforces the appropriate approval and audit path, then applies the change through the managed source workflow.

### Reveal Secret

The user initiates a dedicated secret reveal flow rather than relying on normal read APIs. For secret-reference sources, reveal applies to the linked secret rather than the reference itself.

### Resolve Drift

The user inspects detected drift, understands the affected source and state mismatch, and chooses an allowed repair path.

### Initiate Rollback

The user selects an earlier saved state or backup snapshot and initiates a controlled restore workflow that returns the service to that earlier state.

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
