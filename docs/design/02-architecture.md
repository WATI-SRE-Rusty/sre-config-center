# Config Center Architecture

## System Context

Config Center sits between clients and external configuration systems. It presents a unified API and UI surface while delegating source-specific work to connectors.

```mermaid
graph TB
    Client[Client / Web UI / CI] --> API[Config Center API]
    API --> Registry[Registry]
    API --> Orch[Change Orchestrator]
    API --> Drift[Version and Drift Control]
    API --> Sec[Security and Audit]
    API --> Connectors[Connector Layer]
    Connectors --> Git[GitHub]
    Connectors --> K8s[Kubernetes API]
    Connectors --> NFS[Filestore NFS]
    Connectors --> SM[Secret Manager]
    Orch --> GCS[GCS]
    Sec --> DB[(PostgreSQL)]
    Drift --> DB
```

## Core Components

- `API Server`: exposes read, write, reveal, drift, version, and restore APIs
- `Registry`: resolves services, environments, and registered sources
- `Connector Layer`: converts control-plane requests into source-specific reads and writes
- `Change Orchestrator`: owns `change_request`, scope locking, retries, compensation, and restore execution
- `Version and Drift Control`: owns `source_version`, `drift_record`, repair planning, and drift scans
- `Security and Audit`: owns auth, RBAC, approval integration, reveal protocol enforcement, and audit emission
- `Backup Worker`: stores recoverable snapshots and supports restore workflows

## Connector Boundary

Each connector is responsible for source-specific translation only.

A connector may define:

- what native object it reads
- what native object it writes
- which native version primitive it uses
- what operations are supported for that source type

A connector must not own:

- cross-source orchestration
- retry policy across steps
- rollback decision logic
- drift policy
- approval policy

## Read Path

1. Client requests configuration by `service + environment`.
2. API resolves the registered sources from Registry.
3. Connectors read native state from Git, Kubernetes, NFS, or Secret Manager.
4. Security layer classifies items by sensitivity and applies redaction.
5. API assembles a unified response for the caller.

## Write Path

1. Client submits a write request.
2. API creates a `change_request`.
3. Change Orchestrator locks the `service + environment` scope.
4. Orchestrator validates expected revision data.
5. Connector steps execute in order.
6. Backup and audit side effects are recorded.
7. A new `source_version` is created on success.

## External Dependencies

- GitHub for Helm values and Terragrunt config
- Kubernetes API for ConfigMap and Secret-backed runtime state
- Filestore NFS for file-backed configuration
- GCP Secret Manager for secret value storage
- GCS for snapshot and backup material
- Cloud SQL for metadata and control-plane state
- KMS for backup encryption
- approval provider for sensitive reads and writes

## Design Principles

- source systems remain authoritative for native state
- control-plane behavior is explicit and auditable
- cross-cutting logic stays centralized
- runtime drift is handled through managed workflows, not ad hoc fixes
- rollback creates new current state instead of mutating historical records

## Architectural Domains

The design is organized around five durable domains:

- `Registry`
- `Connector Layer`
- `Change Orchestrator`
- `Version and Drift Control`
- `Security and Audit`

This decomposition is intended to keep future implementation boundaries clear and to prevent connector code from absorbing control-plane responsibilities.
