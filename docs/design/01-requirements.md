# Config Center Requirements

## Problem Definition

WATI configuration is fragmented across multiple storage and runtime systems. Operators lack a single place to inspect configuration, apply controlled changes, track history, detect drift, and recover safely after a bad change.

Today, the operational burden falls on people rather than on the platform:

- source lookup is manual
- write paths differ by source type
- version history is inconsistent
- runtime drift is difficult to detect and expensive to repair
- secret handling rules are not centralized

## Current Sources and Pain Points

| Platform | Source | Current Use | Pain Point |
|----------|--------|-------------|------------|
| GKE | Helm values / ConfigMap | declared non-sensitive config | Git state and runtime state can diverge |
| GKE | Kubernetes Secret | runtime secret values | sensitive changes and reveal behavior are inconsistent |
| GKE | Filestore NFS | mutable file-based config | files can change without centralized version tracking |
| Cloud Run | Terragrunt config JSON | declared non-sensitive config and secret references | declared state is split from secret value storage |
| Cloud Run | Secret Manager | secret values | reference changes and value changes happen in different systems |

## Users

- `SRE`: owns platform safety, drift handling, and recovery
- `service owner`: inspects and changes configuration within allowed scope
- `team lead`: approves or inspects sensitive changes for owned services
- `automation actor`: CI or scripted workflows that need controlled machine access

## In-Scope Capabilities

- unified read and search by `service + environment`
- controlled write orchestration through `change_request`
- version tracking through `source_version`
- drift detection and repair planning through `drift_record`
- rollback as a controlled restore workflow
- centralized sensitive-read and sensitive-write controls
- audit trail without storing plaintext values in PostgreSQL

## Non-Goals

- deployment orchestration
- replacing GitHub, Kubernetes, Secret Manager, or NFS
- free-form editing outside registered sources
- storing plaintext config values in relational metadata tables
- solving unrelated infrastructure component configuration such as ingress controllers or observability stacks

## Success Criteria

- reviewers can understand project scope without reading API or SQL details
- developers and SREs can find exactly one primary document for each major concern
- change safety behavior is defined by explicit models and protocols instead of prose-only descriptions
- secret reveal behavior is documented as a protocol with caching and observability controls
- rollback and drift handling are explained as standard workflows, not one-off operator actions

## Key Business Workflows

### Unified Read

An operator selects a `service` and `environment`, and Config Center returns the aggregated configuration view with sensitivity-based redaction.

### Non-Sensitive Change

A service owner submits a config change. Config Center validates the request, serializes execution, applies the change through the correct connector path, and records a new source version.

### Sensitive Change

A privileged or approved user updates a secret-backed item. Config Center routes the request through approval if required, applies the native secret change, records the resulting version, and emits audit events without exposing plaintext values.

### Drift Inspection

An SRE inspects a detected mismatch between declared state and runtime state. Config Center shows the drift type, affected source, expected version, observed version hint, and the allowed repair path.

### Controlled Rollback

A user selects a historical source version. Config Center computes the impact, creates a restore change request, executes the restore through the proper connector flow, and records a new current version.

## Constraints

- the system must work across Git-backed, Kubernetes-backed, NFS-backed, and Secret Manager-backed sources
- source-specific behavior may differ, but the control-plane contract should remain uniform
- source systems remain authoritative for native state
