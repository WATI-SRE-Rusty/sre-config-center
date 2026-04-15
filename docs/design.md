# WATI Config Center Design

> Version: v4.0
> Date: 2026-04-16
> Status: Draft

## Background

WATI service configuration is currently distributed across multiple systems:

- Git-managed Helm values and Terragrunt JSON
- Kubernetes Secret
- Filestore NFS files
- GCP Secret Manager

This makes it difficult to answer a few basic operational questions with confidence:

- what is the current config for a given service and environment
- who changed it
- whether declared state matches runtime state
- how to recover safely from a bad change

Config Center exists to provide a single control plane for read access, controlled change orchestration, version tracking, drift convergence, and recovery orchestration.

## Goals

- Provide a single view across managed configuration sources
- Apply controlled changes with auditability and rollback support
- Track source versions across declared, managed, and runtime state
- Centralize security-sensitive access and operational controls
- Reduce manual drift repair and ad hoc recovery work

## Non-Goals

- Replace Git, Kubernetes, Secret Manager, or NFS as source systems
- Act as a deployment or rollout system
- Store plaintext configuration values in PostgreSQL
- Support arbitrary editing outside registered and managed sources

## Scope Boundary

Config Center is a control plane. It reads from and writes to source systems through connectors, but those source systems remain authoritative for their own native state.

Within scope:

- unified read and search
- controlled write orchestration
- version bookkeeping
- drift detection and repair planning
- controlled rollback orchestration

Outside scope:

- application deployment execution
- infrastructure provisioning
- replacing existing CI or approval systems

## Core Terms

- `service`: a deployable service or monolithic chart unit
- `environment`: a deployment target such as `mt-prod` or `prod`
- `source`: a managed configuration source such as a Git file, Secret, or NFS file
- `item`: a single key-value entry inside a source
- `change_request`: the only supported entry point for writes
- `source_version`: the version chain for a managed source
- `drift_record`: a detected mismatch across declared, managed, and runtime state

## Document Map

- [Requirements](./design/01-requirements.md)
- [Architecture](./design/02-architecture.md)
- [Change Management](./design/03-change-management.md)
- [Security and Operations](./design/04-security-and-operations.md)
- [API and Data Model](./design/05-api-and-data-model.md)
- [Delivery Plan](./design/06-delivery-plan.md)
