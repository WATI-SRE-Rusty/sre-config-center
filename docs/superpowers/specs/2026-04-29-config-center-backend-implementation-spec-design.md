# Config Center Backend Implementation Spec Design

> Date: 2026-04-29
> Status: Design approved for implementation planning
> Scope: Backend implementation specification, no code

## 1. Purpose

This document defines the backend implementation specification for WATI Config Center based on the current PRD, Technical Design, and UI Design.

It turns the product and technical direction into implementable backend contracts:

- API groups and payload shapes
- data model fields
- request, approval, session, secret-view, and restore state machines
- source adapter rules
- security, audit, redaction, consistency, and failure semantics

It does not define application framework choice, source code layout, database migration syntax, frontend implementation, Google Cloud Console setup steps, or implementation task breakdown.

## 2. Scope And Invariants

Config Center v1 is a Web UI-backed control plane for existing imported configuration sources.

The following invariants are mandatory:

- Google Workspace OpenID Connect is the only v1 login method.
- Only `@clare.ai` Google accounts may sign in.
- v1 API access is session-based and serves the Web frontend only.
- Machine-to-machine authentication, API keys, and CI actors are future scope.
- The backend creates and owns server-side sessions. The frontend must not hold Google access tokens or ID tokens.
- Session cookies must be `Secure`, `HttpOnly`, and `SameSite=Lax` or stricter.
- All state-changing APIs must be protected against CSRF.
- `email` is the local user identity key.
- First login creates a local user automatically with role `dev`.
- Google login proves identity; local `Users & Roles` data decides permissions.
- Default `dev` users can read non-sensitive configuration across the product but cannot view secret plaintext, approve requests, direct apply, or execute restore.
- Source systems remain authoritative for native configuration state.
- PostgreSQL stores control-plane metadata, request records, audit records, version chains, and snapshot references. It must not store plaintext secret values.
- Normal read APIs never return secret plaintext.
- `view_secret` is a governed request type and uses a dedicated single-use consume protocol.
- All writes, sensitive changes, secret rotations, and restores go through `request`.
- Execution is serialized by `service + environment`.
- Restore creates a new current version. It never mutates historical versions.
- Drift detection and reconcile APIs are out of v1 backend scope.

## 3. Backend Domains

### 3.1 API Surface

Owns HTTP request parsing, authentication enforcement, response shapes, validation errors, and API versioning.

It must not write external source systems directly. Source mutations happen through the change orchestrator and connector layer.

### 3.2 Authentication And Session

Owns Google OIDC login, callback validation, domain enforcement, local user bootstrap, server-side sessions, logout, session inspection, and CSRF token support.

It must not decide elevated configuration permissions beyond confirming that a valid active local user is attached to the session.

### 3.3 Registry

Owns registered services, environments, sources, and fragments.

It resolves what managed sources exist for a `service + environment` scope. It does not read live configuration values from native systems.

### 3.4 Security And Policy

Owns role and scope evaluation, approval route selection, sensitive field classification, redaction policy, and action decisions.

It returns decisions such as `allowed`, `request_required`, `approve_only`, or `denied`. It does not execute connector side effects.

### 3.5 Request Control

Owns `request` lifecycle state, request decisions, idempotency records, approval metadata, and legal state transitions.

`request` is the single governed workflow object for `change_config`, `view_secret`, `rotate_secret`, and `restore`.

### 3.6 Change Orchestrator

Owns scope locks, request execution, revision prechecks, backup capture, connector invocation, step history, retry coordination, compensation metadata, and finalize handling.

### 3.7 Version And Snapshot

Owns source version chains, snapshot metadata, restore source material references, and version diff metadata.

### 3.8 Connector Layer

Owns source-native translation for Git-backed files, Kubernetes resources, NFS files, and Secret Manager secrets.

Connectors do not own RBAC, approval, global retry policy, or scope locking.

## 4. API Contract

All API paths below are under `/api/v1`.

### 4.1 Authentication And Session APIs

```http
GET  /auth/google/start
GET  /auth/google/callback
GET  /auth/session
GET  /auth/csrf
POST /auth/logout
```

`GET /auth/google/start` redirects the browser to Google OIDC login.

`GET /auth/google/callback` validates the Google callback, enforces `@clare.ai`, creates or updates the local user identity record, creates a backend session, sets the session cookie, and redirects into the app shell.

`GET /auth/session` returns the current user, session status, and permission summary.

Example authenticated response:

```json
{
  "authenticated": true,
  "user": {
    "id": "usr_123",
    "email": "alice@clare.ai",
    "display_name": "Alice Chen",
    "avatar_url": "https://example.com/avatar.png",
    "role": "dev",
    "status": "active",
    "created_from": "google_sso",
    "last_login_at": "2026-04-29T10:00:00Z"
  },
  "permissions_summary": {
    "can_manage_users": false,
    "can_direct_apply": false,
    "can_view_secret_directly": false,
    "can_approve_requests": false
  },
  "session": {
    "expires_at": "2026-04-30T10:00:00Z",
    "csrf_required": true
  }
}
```

Example unauthenticated response:

```json
{
  "error": {
    "code": "session_required",
    "message": "Sign in is required."
  }
}
```

`GET /auth/csrf` returns a CSRF token for state-changing requests. The token is derived from server-side session state and must not expose session secrets.

`POST /auth/logout` revokes the current session and clears the session cookie.

### 4.2 Service And Environment APIs

```http
GET /services
GET /services/{service}
GET /services/{service}/environments
GET /services/{service}/environments/{environment}
```

These endpoints support Workspace navigation and service/environment summaries.

They require an active session. Responses are filtered by local authorization rules.

### 4.3 Source And Fragment Read APIs

```http
GET /services/{service}/environments/{environment}/sources
GET /services/{service}/environments/{environment}/sources/{sourceId}
GET /services/{service}/environments/{environment}/sources/{sourceId}/fragments/{fragmentId}
```

Fragment read response example:

```json
{
  "service": "whatsapp_inbox",
  "environment": "mt-dev-analytics",
  "source": {
    "id": "src_123",
    "type": "helm_values",
    "display_name": "Helm Config Section",
    "native_revision": "git:abc123"
  },
  "fragment": {
    "id": "frag_123",
    "key": "configmap[common].data",
    "type": "yaml",
    "editable": true,
    "rendering": {
      "mode": "masked",
      "format": "yaml",
      "content": "API_TOKEN: <masked:API_TOKEN>\nREGION: ap-southeast-1"
    },
    "sensitivity": {
      "masked_paths": ["API_TOKEN"],
      "plain_paths": ["REGION"]
    }
  },
  "version": {
    "current_version_id": "ver_123",
    "version_no": 17
  },
  "actions": {
    "can_edit": true,
    "can_submit_change": true,
    "can_direct_apply": false,
    "can_request_view_secret": true,
    "can_restore": false
  }
}
```

Read APIs must fetch current values from native sources through connectors. Config Center does not maintain a separate internal configuration store.

### 4.4 Request APIs

```http
POST /requests
GET  /requests
GET  /requests/{requestId}
POST /requests/{requestId}/submit
POST /requests/{requestId}/approve
POST /requests/{requestId}/reject
POST /requests/{requestId}/execute
POST /requests/{requestId}/retry
POST /requests/{requestId}/cancel
```

Supported `request.type` values:

- `change_config`
- `view_secret`
- `rotate_secret`
- `restore`

Create request example:

```json
{
  "type": "change_config",
  "service": "whatsapp_inbox",
  "environment": "mt-dev-analytics",
  "source_id": "src_123",
  "fragment_id": "frag_123",
  "expected_native_revision": "git:abc123",
  "draft": {
    "format": "yaml",
    "content": "API_TOKEN: <masked:API_TOKEN>\nREGION: ap-southeast-2"
  },
  "reason": "Update analytics region"
}
```

Create request response example:

```json
{
  "request": {
    "id": "req_123",
    "request_no": "REQ-039",
    "type": "change_config",
    "status": "draft",
    "requester_role": "dev",
    "required_approver_role": "tl_or_sre",
    "approval_rule": "non_qa_dev_dev_requires_tl_or_sre",
    "redacted_diff": {
      "summary": "1 value updated",
      "entries": []
    }
  }
}
```

Approve payload:

```json
{
  "reason": "Change reviewed and safe for dev."
}
```

Reject payload:

```json
{
  "reason": "Please confirm downstream service compatibility first."
}
```

`execute` may be called by the Web path for direct apply or by a backend worker. It must still verify session or trusted internal execution identity, request status, scope lock, expected revision, and idempotency.

### 4.5 Secret View APIs

```http
POST /secret-views
POST /secret-views/{secretViewId}/consume
```

`POST /secret-views` creates the single-use secret view material after the corresponding `view_secret` request is approved or direct-view authorization is confirmed.

The governed request payload for secret viewing is created through `POST /requests`:

```json
{
  "type": "view_secret",
  "service": "whatsapp_inbox",
  "environment": "mt-dev-analytics",
  "source_id": "src_secret_123",
  "fragment_id": "frag_secret_123",
  "secret_ref": {
    "kind": "secret_manager",
    "name": "mt-dev-whatsapp-inbox-api-token",
    "key": "latest"
  },
  "reason": "Debug failed webhook delivery."
}
```

Consume response example:

```json
{
  "secret_view_id": "sv_123",
  "value": "plaintext-only-in-response",
  "expires_at": "2026-04-29T10:05:00Z"
}
```

Consume responses must include:

```http
Cache-Control: no-store
Pragma: no-cache
```

Plaintext secret values must not be written to logs, traces, metrics, audit payloads, PostgreSQL, or frontend persistent storage.

### 4.6 Version And Restore APIs

```http
GET  /sources/{sourceId}/versions
GET  /sources/{sourceId}/versions/{versionId}
GET  /sources/{sourceId}/diff?fromVersionId={from}&toVersionId={to}
POST /sources/{sourceId}/versions/{versionId}/restore-preview
```

Restore preview computes redacted impact from current state to the selected version. Actual restore execution is always a `request` with `type=restore`.

### 4.7 Users And Roles APIs

```http
GET   /users
GET   /users/{userId}
PATCH /users/{userId}
GET   /users/{userId}/roles
PUT   /users/{userId}/roles
POST  /policies/evaluate
```

`Users & Roles` must expose:

- email
- display name
- avatar
- status
- role
- team or owner metadata when available
- `created_from=google_sso`
- first login time
- last login time
- permission summary

`PATCH /users/{userId}` may update local metadata such as status or display overrides. It must not change email identity. Elevated role changes should use role APIs and produce audit events.

Policy evaluation request example:

```json
{
  "action": "submit_change_request",
  "service": "whatsapp_inbox",
  "environment": "mt-dev-analytics",
  "source_type": "helm_values",
  "request_type": "change_config"
}
```

Policy evaluation response example:

```json
{
  "decision": "request_required",
  "actor_role": "dev",
  "required_approver_role": "tl_or_sre",
  "approval_rule": "non_qa_dev_dev_requires_tl_or_sre",
  "reason": "Dev users can submit but cannot apply directly in non-QA dev environments."
}
```

Allowed policy decisions:

- `allowed`
- `request_required`
- `approve_only`
- `denied`

### 4.8 Audit APIs

```http
GET /audit-events
GET /audit-events/{auditEventId}
```

Audit APIs return redacted metadata only. They must not return plaintext secret values or raw sensitive payloads.

## 5. Error Contract

All errors use a consistent response shape:

```json
{
  "error": {
    "code": "revision_conflict",
    "message": "The source changed after this request was prepared.",
    "request_id": "req_123",
    "details": {
      "expected_revision": "git:abc123",
      "actual_revision": "git:def456"
    }
  }
}
```

Required error codes:

- `session_required`
- `csrf_required`
- `unsupported_google_domain`
- `user_suspended`
- `permission_denied`
- `validation_error`
- `not_found`
- `invalid_state_transition`
- `revision_conflict`
- `lock_conflict`
- `connector_validation_failed`
- `connector_unavailable`
- `connector_timeout`
- `secret_view_expired`
- `secret_view_consumed`
- `rate_limited`
- `internal_error`

HTTP mapping:

- `400 validation_error`
- `401 session_required`
- `403 csrf_required | unsupported_google_domain | user_suspended | permission_denied`
- `404 not_found`
- `409 invalid_state_transition | revision_conflict | lock_conflict | secret_view_consumed`
- `410 secret_view_expired`
- `422 connector_validation_failed`
- `429 rate_limited`
- `500 internal_error`
- `502 connector_unavailable`
- `504 connector_timeout`

## 6. Data Model

### 6.1 `users`

- `id`
- `email` unique, lowercase, required
- `display_name`
- `avatar_url`
- `role`: `dev | qa | tl | em | sre | admin`
- `status`: `active | suspended`
- `created_from`: `google_sso`
- `first_login_at`
- `last_login_at`
- `created_at`
- `updated_at`

Google login may update `display_name`, `avatar_url`, and `last_login_at`. It must not overwrite local `role` or `status`.

### 6.2 `sessions`

- `id`
- `user_id`
- `session_hash`
- `csrf_secret_hash`
- `ip_address`
- `user_agent`
- `created_at`
- `last_seen_at`
- `expires_at`
- `revoked_at`

The cookie stores only an opaque session credential. It does not store user role, permission data, or Google tokens.

### 6.3 `role_assignments`

- `id`
- `user_id`
- `role`
- `scope_type`: `global | service | service_environment`
- `service_name`
- `environment_name`
- `granted_by`
- `granted_at`
- `revoked_at`

First login creates global `dev` access. Elevated roles are explicit assignments.

### 6.4 `services`

- `id`
- `name`
- `owner_team`
- `deployment_type`: `gke | cloud_run | mixed`
- `status`: `active | archived`
- `created_at`
- `updated_at`

### 6.5 `environments`

- `id`
- `service_id`
- `name`
- `stage`: `dev | stage | prod`
- `is_qa_environment`
- `region`
- `status`: `active | disabled`

### 6.6 `sources`

- `id`
- `service_id`
- `environment_id`
- `source_type`: `helm_values | kubernetes_secret | cloud_run_envs | cloud_run_envs_secret | nfs_file | secret_manager_secret`
- `display_name`
- `native_ref` JSON, redacted metadata only
- `current_version_id`
- `status`: `active | disabled`
- `created_at`
- `updated_at`

### 6.7 `fragments`

- `id`
- `source_id`
- `fragment_key`
- `display_name`
- `fragment_type`: `yaml | json | env_table | secret_table | text_file`
- `selector` JSON
- `sensitivity_policy` JSON
- `editable`
- `created_at`
- `updated_at`

### 6.8 `requests`

- `id`
- `request_no`, for example `REQ-039`
- `type`: `change_config | view_secret | rotate_secret | restore`
- `status`: `draft | pending_approval | approved | executing | conflicted | failed | completed | finalize_failed | cancelled | rejected | expired`
- `service_id`
- `environment_id`
- `source_id`
- `fragment_id`
- `requester_id`
- `requester_role`
- `required_approver_role`
- `approval_rule`
- `idempotency_key`
- `expected_native_revision`
- `payload_ref` or redacted JSON payload
- `redacted_diff`
- `created_at`
- `submitted_at`
- `approved_at`
- `executed_at`
- `completed_at`
- `expires_at`

`payload_ref` points to encrypted external payload material when the request needs recoverable sensitive material. PostgreSQL request payloads remain redacted.

### 6.9 `request_decisions`

- `id`
- `request_id`
- `decision`: `approved | rejected`
- `actor_id`
- `actor_role`
- `reason`
- `created_at`

By default, requesters cannot approve their own requests.

### 6.10 `request_steps`

- `id`
- `request_id`
- `step_name`
- `status`: `pending | running | succeeded | failed | skipped`
- `started_at`
- `finished_at`
- `error_code`
- `redacted_error_message`
- `metadata` JSON, redacted

### 6.11 `source_versions`

- `id`
- `source_id`
- `version_no`
- `parent_version_id`
- `origin_request_id`
- `native_revision`
- `snapshot_id`
- `redacted_summary`
- `created_at`

`version_no` is monotonic within a source. Historical rows are immutable.

### 6.12 `snapshots`

- `id`
- `source_id`
- `storage_uri`
- `content_hash`
- `encryption_key_ref`
- `contains_sensitive_material`
- `created_by_request_id`
- `created_at`

Sensitive snapshot material may live in encrypted object storage. PostgreSQL stores only the reference and metadata.

### 6.13 `restore_jobs`

- `id`
- `request_id`
- `source_id`
- `from_version_id`
- `target_version_id`
- `status`
- `started_at`
- `finished_at`
- `error_code`

### 6.14 `secret_views`

- `id`
- `request_id`
- `source_id`
- `fragment_id`
- `secret_ref` JSON, no plaintext
- `viewer_id`
- `status`: `created | approved | consumed | expired | revoked`
- `single_use_token_hash`
- `expires_at`
- `consumed_at`
- `created_at`

Plaintext is fetched from the native source only during consume.

### 6.15 `audit_events`

- `id`
- `actor_user_id`
- `actor_email`
- `actor_role`
- `action`
- `result`
- `service_id`
- `environment_id`
- `source_id`
- `fragment_id`
- `request_id`
- `client_ip`
- `user_agent`
- `redacted_metadata`
- `created_at`

Audit rows are append-only and redacted.

## 7. State Machines

### 7.1 Session State Machine

States:

- `created`
- `active`
- `expired`
- `revoked`

Transitions:

- `created -> active` after successful login and session persistence
- `active -> expired` after `expires_at`
- `active -> revoked` after logout, suspension, or administrative invalidation

`expired` and `revoked` are terminal.

### 7.2 Request State Machine

States:

- `draft`
- `pending_approval`
- `approved`
- `executing`
- `conflicted`
- `failed`
- `completed`
- `finalize_failed`
- `cancelled`
- `rejected`
- `expired`

Transitions:

- `draft -> pending_approval` when requester submits without direct privilege
- `draft -> approved` when requester has direct apply or direct secret-view privilege
- `pending_approval -> approved` when a valid approver approves
- `pending_approval -> rejected` when a valid approver rejects
- `pending_approval -> expired` when approval TTL expires
- `approved -> executing` when execution starts
- `executing -> completed` when all side effects and finalize steps succeed
- `executing -> conflicted` when expected native revision no longer matches
- `executing -> failed` when validation, connector, or pre-success write step fails
- `executing -> finalize_failed` when source mutation succeeds but metadata finalization does not complete
- `conflicted -> draft` after actor reloads latest state and prepares a new draft
- `failed -> draft` after retry preparation
- `draft -> cancelled` by requester
- `pending_approval -> cancelled` by requester or privileged operator

Terminal states:

- `completed`
- `rejected`
- `expired`
- `cancelled`

`finalize_failed` is not a normal terminal state. It requires operator resolution because the native source may already have changed.

### 7.3 Secret View State Machine

States:

- `created`
- `approved`
- `consumed`
- `expired`
- `revoked`

Transitions:

- `created -> approved` after the `view_secret` request reaches approved state
- `approved -> consumed` after successful single-use consume
- `approved -> expired` after TTL
- `approved -> revoked` after administrative or request-level revocation

`consumed`, `expired`, and `revoked` are terminal.

### 7.4 Restore Job State Machine

Restore is executed through a `request` with `type=restore`. `restore_jobs` track restore-specific execution details.

States:

- `draft`
- `pending_approval`
- `approved`
- `executing`
- `failed`
- `completed`
- `finalize_failed`

Transitions mirror the request lifecycle. Restore always creates a new current source version on success.

## 8. Built-In Approval Rules

The built-in policy model is environment-based and role-based.

### 8.1 Non-QA `dev`

- `dev` can read non-sensitive configuration.
- `dev` can submit change requests where they have scoped edit access.
- `dev` changes require `tl` or `sre` approval.
- `tl`, `em`, and `sre` may direct apply when scoped.
- `tl` or `sre` may approve.

### 8.2 QA `dev`

- Only `qa` and `sre` may modify.
- `qa` changes require `sre` approval.
- `sre` may direct apply.

### 8.3 `stage` And `prod`

- Only `tl`, `em`, and `sre` may submit changes.
- `sre` may direct apply.
- `tl` and `em` changes require `sre` approval.

### 8.4 Secret View

- Default `dev` users cannot direct view secret values.
- A `view_secret` request is required unless the user has explicit elevated role and scope.
- Direct secret view remains a dedicated flow and still emits audit events.
- High-sensitivity scopes may require stricter approval in policy configuration.

### 8.5 Restore

- Restore is stricter than normal edit.
- Default required approver role is `sre`.
- Restore never bypasses request, audit, backup, or version bookkeeping.

## 9. Connector Contract

Each connector implements the same semantic operations:

- `read(source, fragment)`: read current native state and return rendered fragment, native revision, and sensitivity metadata.
- `validate(fragmentDraft)`: validate format and source-specific rules without side effects.
- `diff(current, draft)`: produce a redacted diff for review and audit.
- `backup(source)`: capture full native resource recoverable material before apply.
- `apply(request)`: mutate the native source using the expected native revision.
- `restore(version)`: apply historical material as a new current state.
- `resolveSecret(secretRef)`: read native plaintext only for approved secret view or rotation paths.
- `classifySensitivity(fragment)`: classify fields as plain or masked.

Connector responsibilities stop at source-native behavior. They must not enforce RBAC, approval, request state transitions, global retry policy, or scope locking.

## 10. Source Adapter Rules

### 10.1 Helm Values

Native source: Git-managed Helm values file.

Managed fragments:

- `configmap[api].data`
- `configmap[common].data`
- `configmap[{service}].data`
- other explicitly registered `configmap[*].data` fragments

Read rules:

- Read values file from Git revision.
- Extract only the registered fragment selector.
- Return YAML/text rendering.
- Use `native_revision=git:{sha}`.

Write rules:

- Replace only the managed fragment.
- Do not modify unrelated YAML paths in the values file.
- Use base Git SHA as expected revision.
- Apply produces a new Git revision.

Validation rules:

- YAML parse must succeed.
- Fragment selector must be valid.
- Cross-fragment writes are rejected.

Restore rules:

- Restore extracts old fragment material from snapshot/history.
- Restore writes the old fragment as a new Git revision.
- Restore creates a new `source_version`.

### 10.2 Kubernetes Secret

Native source: Kubernetes Secret resource.

Managed fragment: full secret payload rendered as masked key-value or YAML.

Read rules:

- Read by namespace/name.
- Use `native_revision=k8s:{resourceVersion}`.
- Return masked values by default.

Write rules:

- Unchanged placeholders preserve existing secret values.
- Replaced placeholders create new secret values.
- Add, update, and delete key operations are supported within the managed secret.
- Apply uses `resourceVersion` for conflict detection.

Validation rules:

- Key names must be valid for Kubernetes Secret data.
- Encoded values must be acceptable to Kubernetes.
- Required key policy must still pass after deletion.

Restore rules:

- Restore payload from encrypted snapshot material.
- Patch the Secret and create a new source version from the resulting resourceVersion.

### 10.3 Cloud Run `envs`

Native source: Git-managed Cloud Run config JSON.

Managed fragment: `envs`.

Read rules:

- Read JSON from Git revision.
- Extract `envs`.
- Return key-value table rendering.
- Use `native_revision=git:{sha}`.

Write rules:

- Update only `envs`.
- Do not modify `envs_secret`, runtime settings, or unrelated JSON paths.
- Use Git SHA as expected revision.

Validation rules:

- JSON parse must succeed.
- Environment variable key format must be valid.
- Values suspected to be secrets must be rejected from `envs` and routed to secret binding or secret value workflows.

Restore rules:

- Restore old `envs` fragment into JSON.
- Apply as a new Git revision and new source version.

### 10.4 Cloud Run `envs_secret`

Cloud Run `envs_secret` is a composite interaction model with separate binding and secret value operations.

Binding source:

- Native source: Git-managed Cloud Run config JSON
- Managed fragment: `envs_secret`
- Stores environment variable to `secret_key_ref` binding

Secret value source:

- Native source: Secret Manager secret
- Used by `view_secret` and `rotate_secret`
- Plaintext is never returned by normal fragment read

Binding read rules:

- Read JSON from Git revision.
- Extract `envs_secret`.
- Return env var, masked value placeholder, and Secret Manager reference metadata.

Binding write rules:

- Add, update, or delete env var binding.
- Modify only `envs_secret`.
- Secret Manager names may be auto-derived only when the rule is visible in request payload and review metadata.
- Binding writes do not expose or mutate plaintext secret values.

Secret view rules:

- Secret view resolves the linked Secret Manager secret.
- Plaintext is returned only through `secret_views.consume`.
- Audit metadata records secret reference, actor, request, and scope, never plaintext.

Rotation rules:

- `rotate_secret` creates a new Secret Manager secret version.
- If binding points to a versioned reference, update the binding through the Git-backed binding workflow.
- If binding points to latest alias, only create the new secret version unless policy requires binding update.
- Rotation request records linked binding and resulting secret version metadata.

Restore rules:

- Binding restore restores JSON `envs_secret` binding as a new Git revision.
- Secret value restore creates a new Secret Manager version from encrypted snapshot material.
- Binding restore and secret value restore must be explicit separate restore targets.

### 10.5 NFS File

Native source: Filestore/NFS managed file.

Managed fragment: registered file content or registered file sub-fragment.

Read rules:

- Read file content from registered path.
- Use `native_revision=nfs:{sha256(content)}:{mtime}`.
- Apply masking before returning content.

Write rules:

- Expected revision must match current checksum and mtime hint.
- Write to a temp file.
- Flush and fsync before atomic rename.
- Preserve owner, group, permissions, and mode where possible.

Validation rules:

- File size must be within configured limit.
- Encoding must be valid.
- JSON, YAML, properties, or other declared format must parse successfully.
- Unchanged masked placeholders preserve original values.

Restore rules:

- Restore writes snapshot material to temp file and atomically renames it.
- New checksum becomes the new source version native revision.

## 11. Secret View Protocol

The secret view flow is:

1. User creates a `request` with `type=view_secret`.
2. Policy returns direct approval or pending approval.
3. Approved request creates a `secret_views` row with TTL and single-use token hash.
4. User calls `POST /secret-views/{secretViewId}/consume`.
5. Backend validates session, CSRF, request status, secret view status, TTL, and token.
6. Connector reads plaintext from the native source.
7. Backend returns plaintext once with no-store headers.
8. Backend marks the secret view as consumed.
9. Backend emits redacted audit event.

Secret view controls:

- Plaintext is fetched only during consume.
- Consume is single-use.
- Consumed secret views cannot be replayed.
- Expired secret views cannot be consumed.
- Responses must not be cacheable.
- Logs, traces, metrics, and audit payloads must redact secret values.

## 12. Audit Events

Required audit event actions:

- `auth.login_success`
- `auth.login_rejected_domain`
- `auth.logout`
- `auth.session_expired`
- `user.created_from_sso`
- `user.role_changed`
- `request.created`
- `request.submitted`
- `request.approved`
- `request.rejected`
- `request.cancelled`
- `request.executed`
- `request.failed`
- `secret_view.created`
- `secret_view.consumed`
- `source_version.created`
- `restore.completed`

Audit metadata must include actor, role, target scope, request id, result, timestamp, and redacted operational metadata when applicable.

Authentication and secret view events should include client IP and user agent.

## 13. Consistency And Failure Handling

### 13.1 Scope Locking

Only one `executing` request may hold a lock for a given `service + environment`.

The lock covers normal writes, secret rotations that change bindings, and restore execution.

### 13.2 Idempotency

`POST /requests` and execution endpoints accept an `Idempotency-Key`.

Repeated submission with the same actor, scope, request type, and idempotency key returns the existing request instead of creating duplicate side effects.

### 13.3 Revision Conflicts

Before apply, the orchestrator compares expected native revision against current native revision.

If they differ:

- return `409 revision_conflict`
- move the request to `conflicted`
- require the user to reload latest state and prepare a new draft

### 13.4 Connector Validation Failures

Connector validation failures return `422 connector_validation_failed`.

The response must include redacted validation details that are safe to show in the UI.

### 13.5 Finalize Failures

If native source mutation succeeds but backup, version, request-step, or audit finalization fails, the request moves to `finalize_failed`.

The system must preserve enough step metadata for an operator to determine what happened. It must not report the operation as a normal failed write if the native source may already have changed.

### 13.6 Retry Rules

Retries from `failed` create new request step attempts under the same request lineage.

Retries must re-check session authorization, request state, scope lock, and current native revision.

### 13.7 Restore Rules

Restore always uses historical material to write a new current state. It never marks an old `source_version` as current by mutating history.

## 14. Implementation Readiness Checklist

The backend implementation plan can start when the spec satisfies these checks:

- Google SSO login and session lifecycle are defined.
- Local user creation and role assignment rules are defined.
- v1 exclusion of machine API/auth is explicit.
- Service, environment, source, and fragment read contracts are defined.
- Unified `request` model covers `change_config`, `view_secret`, `rotate_secret`, and `restore`.
- Built-in approval rules align with UI Design.
- Source adapter rules cover Helm, Kubernetes Secret, Cloud Run `envs`, Cloud Run `envs_secret`, and NFS.
- Secret view single-use consume protocol is defined.
- PostgreSQL plaintext secret persistence is prohibited.
- Source version, snapshot, and restore semantics are defined.
- Locking, idempotency, conflict, retry, and `finalize_failed` behavior are defined.
- Drift and reconcile are not part of v1 backend API.
