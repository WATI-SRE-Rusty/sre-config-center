# Config Center Backend API Schema

Status: Review draft  
Source of truth: `apps/api/api/configcenter.api`  
Runtime prefix: `/api/v1`

This document exports the current backend API surface for frontend and integration review. Keep `apps/api/api/configcenter.api` as the implementation source of truth; update this document when the API contract changes.

## Conventions

- Authentication uses the Config Center session cookie, currently `cc_session`.
- JSON field names use `snake_case`.
- Timestamps are serialized as RFC3339 strings.
- Optional response fields may be omitted or returned as an empty string depending on the handler mapping.
- Most protected endpoints return the shared error envelope below. OAuth redirect endpoints may return redirects instead of JSON.

```json
{
  "error": {
    "code": "invalid_request",
    "message": "invalid request",
    "request_id": "optional-request-id"
  }
}
```

Common error codes:

| HTTP | Code | Meaning |
| --- | --- | --- |
| 400 | `invalid_request` | Request body, path, state, or token input is invalid. |
| 401 | `unauthenticated` | Session is missing or expired. |
| 403 | `permission_denied` | Actor is authenticated but lacks scope or role permission. |
| 404 | `not_found` | Requested service, environment, source, fragment, version, request, or user was not found. |
| 409 | `invalid_state_transition`, `scope_locked`, `secret_view_consumed` | Workflow/state conflict. |
| 410 | `secret_view_expired` | Secret view grant is expired. |
| 503 | `service_unavailable`, `source_unavailable` | Backend dependency or native source adapter is unavailable. |

## Endpoint Index

### Auth

| Method | Path | Request | Response | Notes |
| --- | --- | --- | --- | --- |
| `GET` | `/api/v1/auth/google/start` | none | redirect | Starts Google SSO. |
| `GET` | `/api/v1/auth/google/callback` | query params from Google | redirect | Completes Google SSO and sets session cookie. |
| `GET` | `/api/v1/auth/session` | none | `SessionResponse` | Returns current session and permissions. |
| `GET` | `/api/v1/auth/csrf` | none | `CsrfResponse` | Returns CSRF token derived from session. |
| `POST` | `/api/v1/auth/logout` | none | 200 empty body | Revokes current session and clears the session cookie. |

### Health And Metrics

| Method | Path | Request | Response | Notes |
| --- | --- | --- | --- | --- |
| `GET` | `/api/v1/health/live` | none | `HealthResponse` | Process liveness. |
| `GET` | `/api/v1/health/ready` | none | `HealthResponse` | Dependency readiness. |
| `GET` | `/api/v1/metrics` | none | `MetricsResponse` | Lightweight in-process counters. |

### Registry And Managed Source Read

| Method | Path | Request | Response | Notes |
| --- | --- | --- | --- | --- |
| `GET` | `/api/v1/services` | none | `ServiceListResponse` | Lists active services. |
| `GET` | `/api/v1/services/:serviceName` | `ServicePath` | `ServiceResponse` | Service plus environments. |
| `GET` | `/api/v1/services/:serviceName/environments` | `ServicePath` | `EnvironmentListResponse` | Environments for service. |
| `GET` | `/api/v1/services/:serviceName/environments/:environmentName/sources` | `EnvironmentPath` | `SourceListResponse` | Managed sources for a service/environment. |
| `GET` | `/api/v1/services/:serviceName/environments/:environmentName/sources/:sourceId/fragments/:fragmentId` | `FragmentPath` | `FragmentReadResponse` | Reads one fragment. Secret material is masked unless using secret-view protocol. |

### Users And Roles

| Method | Path | Request | Response | Notes |
| --- | --- | --- | --- | --- |
| `GET` | `/api/v1/users` | none | `UserListResponse` | User directory. |
| `GET` | `/api/v1/users/:userId` | `UserPath` | `UserResponse` | Single user. |
| `PATCH` | `/api/v1/users/:userId` | `UpdateUserRequest` | `UserResponse` | Updates user status/profile fields. |
| `GET` | `/api/v1/users/:userId/roles` | `UserPath` | `UserRolesResponse` | Active role assignments. |
| `PUT` | `/api/v1/users/:userId/roles` | `UpdateUserRolesRequest` | `UserRolesResponse` | Replaces active role assignments transactionally. |

### Policy

| Method | Path | Request | Response | Notes |
| --- | --- | --- | --- | --- |
| `POST` | `/api/v1/policies/evaluate` | `PolicyEvaluateRequest` | `PolicyEvaluateResponse` | Evaluates actor action against service/environment scope. |

### Requests And Approval Workflow

| Method | Path | Request | Response | Notes |
| --- | --- | --- | --- | --- |
| `POST` | `/api/v1/requests` | `CreateRequestBody` | `RequestResponse` | Creates draft request. Idempotency key is scoped by requester/service/environment/type. |
| `POST` | `/api/v1/requests/:requestId/submit` | `RequestPath` | `RequestResponse` | Submits draft or direct-approves when policy allows. |
| `POST` | `/api/v1/requests/:requestId/approve` | `RequestDecisionRequest` | `RequestResponse` | Approves pending request. Secret-view approvals return a one-time grant. |
| `POST` | `/api/v1/requests/:requestId/reject` | `RequestDecisionRequest` | `RequestResponse` | Rejects pending request. |
| `POST` | `/api/v1/requests/:requestId/cancel` | `RequestDecisionRequest` | `RequestResponse` | Cancels request when allowed. |
| `POST` | `/api/v1/requests/:requestId/retry` | `RequestDecisionRequest` | `RequestResponse` | Retries failed/finalize-failed request when allowed. |
| `POST` | `/api/v1/requests/:requestId/execute` | `RequestPath` | `RequestResponse` | Executes approved request. Start is atomic by request status and service/environment scope lock. |

### Secret Views

| Method | Path | Request | Response | Notes |
| --- | --- | --- | --- | --- |
| `POST` | `/api/v1/secret-views/:secretViewId/consume` | `SecretViewConsumeRequest` | `SecretViewConsumeResponse` | Consumes one-time secret-view token and returns plaintext once. |

### Versions And Restore

| Method | Path | Request | Response | Notes |
| --- | --- | --- | --- | --- |
| `GET` | `/api/v1/sources/:sourceId/versions` | `SourceVersionsPath` | `SourceVersionListResponse` | Lists source versions newest/current ordering by repository query. |
| `POST` | `/api/v1/restore/preview` | `RestorePreviewRequest` | `RestorePreviewResponse` | Previews version restore impact. |
| `POST` | `/api/v1/restore/requests` | `RestoreRequestBody` | `RequestResponse` | Creates restore request and restore job transactionally. |

## Domain Values

These are implementation values used by current policy/state logic.

### Roles

`dev`, `qa`, `tl`, `em`, `sre`, `admin`

### Role Scope Types

`global`, `service`, `service_environment`

### Policy Actions

`edit_fragment`, `request_secret`, `rotate_secret`, `restore`, `direct_apply`, `approve_request`, `manage_users`, `read_registry`

### Request Types

`change_config`, `view_secret`, `rotate_secret`, `restore`

### Request Statuses

`draft`, `pending_approval`, `approved`, `executing`, `conflicted`, `failed`, `completed`, `finalize_failed`, `cancelled`, `rejected`, `expired`

### Source Types

`helm_values`, `cloud_run_envs`, `cloud_run_envs_secret`, `secret_manager_secret`, `kubernetes_secret`, `nfs_file`

## Schemas

The schemas below mirror `apps/api/api/configcenter.api`.

### ErrorBody

```json
{
  "code": "string",
  "message": "string",
  "request_id": "string optional"
}
```

### ErrorResponse

```json
{
  "error": "ErrorBody"
}
```

### HealthResponse

```json
{
  "status": "string",
  "checks": {
    "name": "status"
  }
}
```

### MetricsResponse

```json
{
  "uptime_seconds": 0,
  "requests_total": 0,
  "secret_views_total": 0,
  "source_versions_total": 0,
  "restore_jobs_total": 0
}
```

### PermissionSummary

```json
{
  "can_manage_users": true,
  "can_direct_apply": true,
  "can_view_secret_directly": true,
  "can_approve_requests": true
}
```

### UserInfo

```json
{
  "id": "string",
  "email": "string",
  "display_name": "string",
  "avatar_url": "string optional",
  "role": "string",
  "status": "string",
  "created_from": "string",
  "last_login_at": "string optional"
}
```

### UserSummary

```json
{
  "id": "string",
  "email": "string",
  "display_name": "string",
  "avatar_url": "string optional",
  "role": "string",
  "status": "string",
  "created_from": "string",
  "first_login_at": "string optional",
  "last_login_at": "string optional",
  "permissions_summary": "PermissionSummary"
}
```

### UserListResponse

```json
{
  "users": ["UserSummary"]
}
```

### UserResponse

```json
{
  "user": "UserSummary"
}
```

### UserPath

```json
{
  "userId": "path string"
}
```

### UpdateUserRequest

```json
{
  "userId": "path string",
  "status": "string optional",
  "display_name": "string optional"
}
```

### RoleAssignmentInput

```json
{
  "role": "string",
  "scope_type": "string",
  "service_name": "string optional",
  "environment_name": "string optional"
}
```

### RoleAssignmentInfo

```json
{
  "id": "string",
  "role": "string",
  "scope_type": "string",
  "service_name": "string optional",
  "environment_name": "string optional",
  "granted_by": "string optional",
  "granted_at": "string"
}
```

### UserRolesResponse

```json
{
  "user_id": "string",
  "roles": ["RoleAssignmentInfo"]
}
```

### UpdateUserRolesRequest

```json
{
  "userId": "path string",
  "roles": ["RoleAssignmentInput"],
  "reason": "string"
}
```

### SessionInfo

```json
{
  "expires_at": "string",
  "csrf_required": true
}
```

### SessionResponse

```json
{
  "authenticated": true,
  "user": "UserInfo",
  "permissions_summary": "PermissionSummary",
  "session": "SessionInfo"
}
```

### CsrfResponse

```json
{
  "token": "string"
}
```

### ServiceSummary

```json
{
  "id": "string",
  "name": "string",
  "owner_team": "string",
  "deployment_type": "string",
  "status": "string"
}
```

### ServiceListResponse

```json
{
  "services": ["ServiceSummary"]
}
```

### EnvironmentSummary

```json
{
  "id": "string",
  "name": "string",
  "stage": "string",
  "is_qa_environment": true,
  "region": "string optional",
  "status": "string",
  "source_count": 0
}
```

### SourceSummary

```json
{
  "id": "string",
  "source_type": "string",
  "display_name": "string",
  "native_ref": "string",
  "current_version_id": "string optional",
  "status": "string",
  "fragment_count": 0
}
```

### FragmentSummary

```json
{
  "id": "string",
  "fragment_key": "string",
  "display_name": "string",
  "fragment_type": "string",
  "editable": true,
  "sensitivity_policy": "string",
  "actions": ["string"]
}
```

### ServiceResponse

```json
{
  "service": "ServiceSummary",
  "environments": ["EnvironmentSummary"]
}
```

### EnvironmentListResponse

```json
{
  "service": "ServiceSummary",
  "environments": ["EnvironmentSummary"]
}
```

### SourceListResponse

```json
{
  "service": "ServiceSummary",
  "environment": "EnvironmentSummary",
  "sources": ["SourceSummary"]
}
```

### FragmentVersionInfo

```json
{
  "source_version_id": "string optional",
  "native_revision": "string"
}
```

### FragmentContent

```json
{
  "format": "string",
  "rendered": "string",
  "masked_paths": ["string"],
  "plain_paths": ["string"]
}
```

### FragmentReadResponse

```json
{
  "service": "ServiceSummary",
  "environment": "EnvironmentSummary",
  "source": "SourceSummary",
  "fragment": "FragmentSummary",
  "version": "FragmentVersionInfo",
  "content": "FragmentContent",
  "actions": ["string"]
}
```

### ServicePath

```json
{
  "serviceName": "path string"
}
```

### EnvironmentPath

```json
{
  "serviceName": "path string",
  "environmentName": "path string"
}
```

### FragmentPath

```json
{
  "serviceName": "path string",
  "environmentName": "path string",
  "sourceId": "path string",
  "fragmentId": "path string"
}
```

### PolicyEvaluateRequest

```json
{
  "action": "string",
  "service": "string",
  "environment": "string",
  "source_type": "string optional",
  "request_type": "string optional"
}
```

### PolicyEvaluateResponse

```json
{
  "decision": "string",
  "actor_role": "string",
  "required_approver_role": "string optional",
  "approval_rule": "string optional",
  "reason": "string"
}
```

### CreateRequestBody

```json
{
  "type": "string",
  "service": "string",
  "environment": "string",
  "source_id": "string",
  "fragment_id": "string optional",
  "expected_native_revision": "string optional",
  "reason": "string",
  "idempotency_key": "string optional",
  "redacted_payload": "string optional",
  "redacted_diff": "string optional"
}
```

### RequestInfo

```json
{
  "id": "string",
  "request_no": "string",
  "type": "string",
  "status": "string",
  "requester_role": "string",
  "required_approver_role": "string optional",
  "approval_rule": "string optional"
}
```

### RequestResponse

```json
{
  "request": "RequestInfo",
  "secret_view": "SecretViewGrantInfo optional"
}
```

### RequestPath

```json
{
  "requestId": "path string"
}
```

### RequestDecisionRequest

```json
{
  "requestId": "path string",
  "reason": "string"
}
```

### SecretViewGrantInfo

```json
{
  "id": "string optional",
  "token": "string optional",
  "expires_at": "string optional"
}
```

### SecretViewConsumeRequest

```json
{
  "secretViewId": "path string",
  "token": "string"
}
```

### SecretViewConsumeResponse

```json
{
  "secret_view_id": "string",
  "value": "string",
  "expires_at": "string"
}
```

### SourceVersionsPath

```json
{
  "sourceId": "path string"
}
```

### SourceVersionInfo

```json
{
  "id": "string",
  "source_id": "string",
  "version_no": 0,
  "native_revision": "string",
  "snapshot_id": "string optional",
  "created_at": "string"
}
```

### SourceVersionListResponse

```json
{
  "versions": ["SourceVersionInfo"]
}
```

### RestorePreviewRequest

```json
{
  "source_id": "string",
  "from_version_id": "string",
  "target_version_id": "string"
}
```

### RestorePreviewResponse

```json
{
  "source_id": "string",
  "from_version": "SourceVersionInfo",
  "target_version": "SourceVersionInfo",
  "impact": "string",
  "redacted_summary": "string"
}
```

### RestoreRequestBody

```json
{
  "type": "string",
  "service": "string",
  "environment": "string",
  "source_id": "string",
  "from_version_id": "string",
  "target_version_id": "string",
  "reason": "string",
  "idempotency_key": "string optional"
}
```

## CRUD Example Cases With Mock Data

Use these examples as frontend mock fixtures or integration smoke-test cases. All protected requests assume:

```http
Cookie: cc_session=mock-session-token
Content-Type: application/json
```

Config Center does not expose delete endpoints for managed services, environments, sources, fragments, requests, users, or roles. Removal-like behavior is modeled as workflow actions such as `cancel`, `reject`, or role replacement.

### Mock Identity

```json
{
  "actor": {
    "id": "usr-actor",
    "email": "actor@example.test",
    "display_name": "Avery SRE",
    "role": "sre",
    "status": "active"
  }
}
```

### Read: Current Session

```http
GET /api/v1/auth/session
```

```json
{
  "authenticated": true,
  "user": {
    "id": "usr-actor",
    "email": "actor@example.test",
    "display_name": "Avery SRE",
    "avatar_url": "https://example.test/avatars/avery.png",
    "role": "sre",
    "status": "active",
    "created_from": "google",
    "last_login_at": "2026-05-12T02:30:00Z"
  },
  "permissions_summary": {
    "can_manage_users": true,
    "can_direct_apply": true,
    "can_view_secret_directly": true,
    "can_approve_requests": true
  },
  "session": {
    "expires_at": "2026-05-12T10:30:00Z",
    "csrf_required": true
  }
}
```

### Read: Service Registry

```http
GET /api/v1/services
```

```json
{
  "services": [
    {
      "id": "svc-001",
      "name": "whatsapp_inbox",
      "owner_team": "Inbox Platform",
      "deployment_type": "cloud_run",
      "status": "active"
    },
    {
      "id": "svc-002",
      "name": "campaign-service",
      "owner_team": "Growth Platform",
      "deployment_type": "gke",
      "status": "active"
    }
  ]
}
```

```http
GET /api/v1/services/whatsapp_inbox
```

```json
{
  "service": {
    "id": "svc-001",
    "name": "whatsapp_inbox",
    "owner_team": "Inbox Platform",
    "deployment_type": "cloud_run",
    "status": "active"
  },
  "environments": [
    {
      "id": "env-dev",
      "name": "mt-dev",
      "stage": "dev",
      "is_qa_environment": true,
      "region": "asia-east2",
      "status": "active",
      "source_count": 2
    },
    {
      "id": "env-prod",
      "name": "mt-prod",
      "stage": "prod",
      "is_qa_environment": false,
      "region": "asia-east2",
      "status": "active",
      "source_count": 1
    }
  ]
}
```

### Read: Managed Sources And Fragment

```http
GET /api/v1/services/whatsapp_inbox/environments/mt-dev/sources
```

```json
{
  "service": {
    "id": "svc-001",
    "name": "whatsapp_inbox",
    "owner_team": "Inbox Platform",
    "deployment_type": "cloud_run",
    "status": "active"
  },
  "environment": {
    "id": "env-dev",
    "name": "mt-dev",
    "stage": "dev",
    "is_qa_environment": true,
    "region": "asia-east2",
    "status": "active",
    "source_count": 2
  },
  "sources": [
    {
      "id": "src-env",
      "source_type": "cloud_run_envs",
      "display_name": "Cloud Run environment variables",
      "native_ref": "projects/wati-dev/locations/asia-east2/services/whatsapp-inbox",
      "current_version_id": "ver-env-002",
      "status": "active",
      "fragment_count": 1
    },
    {
      "id": "src-secret",
      "source_type": "cloud_run_envs_secret",
      "display_name": "Cloud Run secret bindings",
      "native_ref": "projects/wati-dev/repos/config/cloud-run/whatsapp_inbox.json",
      "current_version_id": "ver-secret-004",
      "status": "active",
      "fragment_count": 2
    }
  ]
}
```

```http
GET /api/v1/services/whatsapp_inbox/environments/mt-dev/sources/src-env/fragments/frag-envs
```

```json
{
  "service": {
    "id": "svc-001",
    "name": "whatsapp_inbox",
    "owner_team": "Inbox Platform",
    "deployment_type": "cloud_run",
    "status": "active"
  },
  "environment": {
    "id": "env-dev",
    "name": "mt-dev",
    "stage": "dev",
    "is_qa_environment": true,
    "region": "asia-east2",
    "status": "active",
    "source_count": 2
  },
  "source": {
    "id": "src-env",
    "source_type": "cloud_run_envs",
    "display_name": "Cloud Run environment variables",
    "native_ref": "projects/wati-dev/locations/asia-east2/services/whatsapp-inbox",
    "current_version_id": "ver-env-002",
    "status": "active",
    "fragment_count": 1
  },
  "fragment": {
    "id": "frag-envs",
    "fragment_key": "envs",
    "display_name": "Runtime env vars",
    "fragment_type": "env_table",
    "editable": true,
    "sensitivity_policy": "mask_sensitive_keys",
    "actions": ["view_current", "create_change_request"]
  },
  "version": {
    "source_version_id": "ver-env-002",
    "native_revision": "rv-001"
  },
  "content": {
    "format": "env_table",
    "rendered": "LOG_LEVEL=info\nFEATURE_SEARCH=true\nPAYMENT_TIMEOUT_MS=3000",
    "masked_paths": [],
    "plain_paths": ["LOG_LEVEL", "FEATURE_SEARCH", "PAYMENT_TIMEOUT_MS"]
  },
  "actions": ["view_current", "create_change_request"]
}
```

### Read: Masked Secret Fragment

```http
GET /api/v1/services/whatsapp_inbox/environments/mt-prod/sources/src-secret/fragments/frag-secret
```

```json
{
  "service": {
    "id": "svc-001",
    "name": "whatsapp_inbox",
    "owner_team": "Inbox Platform",
    "deployment_type": "cloud_run",
    "status": "active"
  },
  "environment": {
    "id": "env-prod",
    "name": "mt-prod",
    "stage": "prod",
    "is_qa_environment": false,
    "region": "asia-east2",
    "status": "active",
    "source_count": 1
  },
  "source": {
    "id": "src-secret",
    "source_type": "kubernetes_secret",
    "display_name": "Runtime Kubernetes Secret",
    "native_ref": "namespace/whatsapp-inbox/secret/runtime",
    "current_version_id": "ver-secret-004",
    "status": "active",
    "fragment_count": 1
  },
  "fragment": {
    "id": "frag-secret",
    "fragment_key": "envs_secret",
    "display_name": "Secret env vars",
    "fragment_type": "secret_table",
    "editable": true,
    "sensitivity_policy": "always_mask",
    "actions": ["view_current", "request_secret"]
  },
  "version": {
    "source_version_id": "ver-secret-004",
    "native_revision": "rv-123"
  },
  "content": {
    "format": "secret_table",
    "rendered": "DB_PASSWORD=********\nFACEBOOK_ACCESS_TOKEN=********",
    "masked_paths": ["DB_PASSWORD", "FACEBOOK_ACCESS_TOKEN"],
    "plain_paths": []
  },
  "actions": ["view_current", "request_secret"]
}
```

### Create: Change Request Draft

```http
POST /api/v1/requests
```

```json
{
  "type": "change_config",
  "service": "whatsapp_inbox",
  "environment": "mt-dev",
  "source_id": "src-env",
  "fragment_id": "frag-envs",
  "expected_native_revision": "rv-001",
  "reason": "Temporarily increase logging while debugging webhook delivery.",
  "idempotency_key": "idem-change-log-level-20260512",
  "redacted_payload": "{\"LOG_LEVEL\":\"debug\",\"FEATURE_SEARCH\":\"true\",\"PAYMENT_TIMEOUT_MS\":\"3000\"}",
  "redacted_diff": "{\"LOG_LEVEL\":[\"info\",\"debug\"]}"
}
```

```json
{
  "request": {
    "id": "req-001",
    "request_no": "REQ-1704103200",
    "type": "change_config",
    "status": "draft",
    "requester_role": "dev",
    "required_approver_role": "tl",
    "approval_rule": "dev_change_requires_tl"
  }
}
```

### Workflow Action: Submit, Approve, Execute

```http
POST /api/v1/requests/req-001/submit
```

```json
{
  "request": {
    "id": "req-001",
    "request_no": "REQ-1704103200",
    "type": "change_config",
    "status": "pending_approval",
    "requester_role": "dev",
    "required_approver_role": "tl",
    "approval_rule": "dev_change_requires_tl"
  }
}
```

```http
POST /api/v1/requests/req-001/approve
```

```json
{
  "reason": "Diff is scoped to LOG_LEVEL and safe for mt-dev."
}
```

```json
{
  "request": {
    "id": "req-001",
    "request_no": "REQ-1704103200",
    "type": "change_config",
    "status": "approved",
    "requester_role": "dev",
    "required_approver_role": "tl",
    "approval_rule": "dev_change_requires_tl"
  }
}
```

```http
POST /api/v1/requests/req-001/execute
```

```json
{
  "request": {
    "id": "req-001",
    "request_no": "REQ-1704103200",
    "type": "change_config",
    "status": "completed",
    "requester_role": "dev",
    "required_approver_role": "tl",
    "approval_rule": "dev_change_requires_tl"
  }
}
```

### Workflow Action: Reject Or Cancel

```http
POST /api/v1/requests/req-001/reject
```

```json
{
  "reason": "Please include the rollback condition before resubmitting."
}
```

```json
{
  "request": {
    "id": "req-001",
    "request_no": "REQ-1704103200",
    "type": "change_config",
    "status": "rejected",
    "requester_role": "dev",
    "required_approver_role": "tl",
    "approval_rule": "dev_change_requires_tl"
  }
}
```

```http
POST /api/v1/requests/req-001/cancel
```

```json
{
  "reason": "No longer needed after upstream fix."
}
```

```json
{
  "request": {
    "id": "req-001",
    "request_no": "REQ-1704103200",
    "type": "change_config",
    "status": "cancelled",
    "requester_role": "dev",
    "required_approver_role": "tl",
    "approval_rule": "dev_change_requires_tl"
  }
}
```

### Create: Secret View Request And Consume

```http
POST /api/v1/requests
```

```json
{
  "type": "view_secret",
  "service": "whatsapp_inbox",
  "environment": "mt-prod",
  "source_id": "src-secret",
  "fragment_id": "frag-secret",
  "expected_native_revision": "rv-123",
  "reason": "Verify production webhook credential during incident INC-2026-0512.",
  "idempotency_key": "idem-view-secret-inc-2026-0512",
  "redacted_payload": "{\"secret\":\"projects/wati-prod/secrets/whatsapp-db-password\"}",
  "redacted_diff": "{}"
}
```

```json
{
  "request": {
    "id": "req-secret-001",
    "request_no": "REQ-1704103300",
    "type": "view_secret",
    "status": "draft",
    "requester_role": "sre",
    "required_approver_role": "em",
    "approval_rule": "prod_secret_requires_em"
  }
}
```

When approved by a permitted approver, the response includes a one-time grant:

```http
POST /api/v1/requests/req-secret-001/approve
```

```json
{
  "reason": "Approved for incident verification."
}
```

```json
{
  "request": {
    "id": "req-secret-001",
    "request_no": "REQ-1704103300",
    "type": "view_secret",
    "status": "approved",
    "requester_role": "sre",
    "required_approver_role": "em",
    "approval_rule": "prod_secret_requires_em"
  },
  "secret_view": {
    "id": "secret_view-001",
    "token": "svt_mock_one_time_token",
    "expires_at": "2026-05-12T03:00:00Z"
  }
}
```

```http
POST /api/v1/secret-views/secret_view-001/consume
```

```json
{
  "token": "svt_mock_one_time_token"
}
```

```json
{
  "secret_view_id": "secret_view-001",
  "value": "mock-prod-db-password-plaintext-once",
  "expires_at": "2026-05-12T03:00:00Z"
}
```

### Update: User Profile Or Status

```http
PATCH /api/v1/users/usr-dev
```

```json
{
  "display_name": "Dev User Renamed",
  "status": "active"
}
```

```json
{
  "user": {
    "id": "usr-dev",
    "email": "dev@example.test",
    "display_name": "Dev User Renamed",
    "avatar_url": "https://example.test/avatars/dev.png",
    "role": "dev",
    "status": "active",
    "created_from": "google",
    "first_login_at": "2026-05-01T08:00:00Z",
    "last_login_at": "2026-05-12T02:00:00Z",
    "permissions_summary": {
      "can_manage_users": false,
      "can_direct_apply": false,
      "can_view_secret_directly": false,
      "can_approve_requests": false
    }
  }
}
```

### Replace: User Roles

```http
PUT /api/v1/users/usr-dev/roles
```

```json
{
  "roles": [
    {
      "role": "dev",
      "scope_type": "service_environment",
      "service_name": "whatsapp_inbox",
      "environment_name": "mt-dev"
    },
    {
      "role": "qa",
      "scope_type": "service",
      "service_name": "campaign-service"
    }
  ],
  "reason": "Align access with current squad ownership."
}
```

```json
{
  "user_id": "usr-dev",
  "roles": [
    {
      "id": "role-001",
      "role": "dev",
      "scope_type": "service_environment",
      "service_name": "whatsapp_inbox",
      "environment_name": "mt-dev",
      "granted_by": "usr-actor",
      "granted_at": "2026-05-12T02:40:00Z"
    },
    {
      "id": "role-002",
      "role": "qa",
      "scope_type": "service",
      "service_name": "campaign-service",
      "granted_by": "usr-actor",
      "granted_at": "2026-05-12T02:40:00Z"
    }
  ]
}
```

### Read: Policy Evaluation

```http
POST /api/v1/policies/evaluate
```

```json
{
  "action": "edit_fragment",
  "service": "whatsapp_inbox",
  "environment": "mt-dev",
  "source_type": "cloud_run_envs",
  "request_type": "change_config"
}
```

```json
{
  "decision": "requires_approval",
  "actor_role": "dev",
  "required_approver_role": "tl",
  "approval_rule": "dev_change_requires_tl",
  "reason": "Developer changes in QA dev environments require TL approval."
}
```

### Read: Source Versions

```http
GET /api/v1/sources/src-env/versions
```

```json
{
  "versions": [
    {
      "id": "ver-env-002",
      "source_id": "src-env",
      "version_no": 2,
      "native_revision": "rv-002",
      "snapshot_id": "snap-env-002",
      "created_at": "2026-05-12T02:45:00Z"
    },
    {
      "id": "ver-env-001",
      "source_id": "src-env",
      "version_no": 1,
      "native_revision": "rv-001",
      "snapshot_id": "snap-env-001",
      "created_at": "2026-05-11T09:15:00Z"
    }
  ]
}
```

### Create: Restore Preview And Restore Request

```http
POST /api/v1/restore/preview
```

```json
{
  "source_id": "src-env",
  "from_version_id": "ver-env-002",
  "target_version_id": "ver-env-001"
}
```

```json
{
  "source_id": "src-env",
  "from_version": {
    "id": "ver-env-002",
    "source_id": "src-env",
    "version_no": 2,
    "native_revision": "rv-002",
    "snapshot_id": "snap-env-002",
    "created_at": "2026-05-12T02:45:00Z"
  },
  "target_version": {
    "id": "ver-env-001",
    "source_id": "src-env",
    "version_no": 1,
    "native_revision": "rv-001",
    "snapshot_id": "snap-env-001",
    "created_at": "2026-05-11T09:15:00Z"
  },
  "impact": "restore source src-env from version 2 to version 1",
  "redacted_summary": "{\"from_native_revision\":\"rv-002\",\"target_native_revision\":\"rv-001\",\"secret_values\":\"redacted\"}"
}
```

```http
POST /api/v1/restore/requests
```

```json
{
  "type": "restore",
  "service": "whatsapp_inbox",
  "environment": "mt-dev",
  "source_id": "src-env",
  "from_version_id": "ver-env-002",
  "target_version_id": "ver-env-001",
  "reason": "Rollback LOG_LEVEL after incident validation.",
  "idempotency_key": "idem-restore-src-env-20260512"
}
```

```json
{
  "request": {
    "id": "req-restore-001",
    "request_no": "REQ-1704103400",
    "type": "restore",
    "status": "draft",
    "requester_role": "sre",
    "required_approver_role": "tl",
    "approval_rule": "restore_requires_tl"
  }
}
```

### Error Example: Stale Native Revision

```http
POST /api/v1/requests/req-001/execute
```

```json
{
  "error": {
    "code": "invalid_state_transition",
    "message": "request is not approved"
  }
}
```

## Review Notes

- `RestoreRequestBody.type` exists in the generated contract but the current restore logic ignores it and always creates request type `restore`.
- `CreateRequestBody.redacted_payload` and `redacted_diff` are strings containing JSON payloads, not nested JSON objects. Invalid JSON is rejected when present.
- `FragmentReadResponse.content.rendered` is intentionally masked for sensitive source types. Plaintext secret access must go through the secret-view grant and consume flow.
- `POST /api/v1/requests/:requestId/execute` uses a service/environment execution lock and an atomic `approved -> executing` start transition.
