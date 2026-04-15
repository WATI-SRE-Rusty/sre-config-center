# Config Center API and Data Model

## Domain Objects

- `service`
- `environment`
- `source`
- `item`
- `change_request`
- `source_version`
- `drift_record`
- `restore_job`

## Object Relationships

- a `service` has many `environment` entries
- an `environment` resolves to many managed `source` entries
- a `source` has many `source_version` entries
- a `change_request` may advance one or more source versions
- a `drift_record` may reference a repair change request
- a `restore_job` references the target version and its originating change request

```mermaid
graph LR
    Service --> Environment
    Environment --> Source
    Source --> SourceVersion
    ChangeRequest --> SourceVersion
    DriftRecord --> ChangeRequest
    RestoreJob --> ChangeRequest
```

## External API

### Read APIs

- `GET /services`
- `GET /services/:svc`
- `GET /services/:svc/envs/:env`
- `GET /services/:svc/envs/:env/configs/:type`
- `GET /services/:svc/envs/:env/configs/:type/:key`

### Change APIs

- `POST /change-requests`
- `GET /change-requests/:id`
- `POST /change-requests/:id/retry`

### Sensitive Access APIs

- `POST /services/:svc/envs/:env/configs/:type/:key/reveal`

### Drift APIs

- `GET /drifts`
- `POST /drifts/scan`
- `POST /drifts/:id/reconcile`

### Version APIs

- `GET /sources/:sourceId/versions`
- `GET /sources/:sourceId/versions/:versionId`
- `GET /sources/:sourceId/diff?from=A&to=B`
- `POST /sources/:sourceId/versions/:versionId/restore`
- `GET /restore-jobs/:id`

## State Machines

Primary state machines:

- `change_request`
- `drift_record`
- `restore_job`

Suggested `restore_job` statuses:

- `pending_approval`
- `queued`
- `executing`
- `succeeded`
- `failed`
- `cancelled`

Suggested `drift_record` statuses:

- `open`
- `reconciling`
- `resolved`
- `ignored`

## Database Model

### `services`

Stores registered services, supported platforms, and source registration metadata.

### `users`

Stores user identity and scope metadata for RBAC decisions.

### `api_keys`

Stores hashed machine credentials and expiry or revocation metadata.

### `audit_logs`

Stores append-only audit events without plaintext values.

### `change_requests`

Stores write intent, status, expected revision, approval context, and step history.

### `source_versions`

Stores version chains per managed source, including native version hints and recovery snapshot location.

### `restore_jobs`

Stores restore-specific execution tracking for rollback workflows.

### `drift_records`

Stores detected mismatches, status, and optional repair linkage.

### `config_changes`

Stores change backup metadata and snapshot references.

### `snapshots`

Stores full snapshot metadata for diff and restore use cases.

## Consistency Constraints

- only one active execution lock may exist per `service + environment`
- `source_version.version_no` must be monotonic within a source
- restore creates a new current version instead of mutating historical rows
- audit records must never contain plaintext secret values
- sensitive reveal must not reuse generic read endpoints

## Modeling Notes

The API and data model are intentionally separated from requirements and architecture docs so that readers can inspect contracts and storage shape without re-reading project background.
