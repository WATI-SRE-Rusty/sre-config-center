# Config Center Security and Operations

## Authentication and Identity

Supported identities:

- Google OAuth for interactive users
- API keys for automation and CI

Runtime identities must be split by responsibility:

- API runtime identity
- backup worker identity
- restore or break-glass identity

The goal is to keep routine read and write access separate from high-risk recovery permissions.

## RBAC Boundary

Permissions are scoped by `service + environment`.

Representative roles:

- `viewer`
- `editor`
- `team_lead`
- `sre`
- `admin`

Authorization decisions apply separately to:

- read
- sensitive reveal
- non-sensitive write
- sensitive write
- reconcile
- restore

## Secret Reveal Protocol

Secret reveal must not be treated as a normal read path. It is a separate protocol with stricter access, observability, and caching behavior.

### Required Reveal Controls

- reveal uses a dedicated endpoint or flow rather than piggybacking on list APIs
- the server issues a single-use reveal token with explicit TTL
- the reveal token is consumed once and then invalidated server-side
- responses include `Cache-Control: no-store`
- the client keeps plaintext only in memory
- logs, traces, metrics, and audit payloads redact values
- high-sensitivity environments may require step-up authentication or second approval

### Reveal Audit Fields

Reveal audit records should include:

- actor
- target service and environment
- source and key
- approval identifier or reason
- request timestamp

Reveal audit records must never include plaintext values.

## Approval Workflow

Approval applies to:

- sensitive reveal
- sensitive writes
- high-risk reconcile actions
- high-risk restore actions

Config Center should integrate with an external approval provider, but approval outcome must still be recorded in control-plane state.

## Audit and Redaction

Audit is append-only at the control-plane layer.

Redaction rules:

- PostgreSQL metadata tables never store plaintext values
- request and response logs never store plaintext values
- tracing spans and structured log fields redact sensitive payloads
- metric labels never include secret value material

## Backup and Restore Controls

Backups store recoverable material for change and snapshot history.

Rules:

- backup encryption is required for sensitive material
- restore reads from recoverable snapshot material but executes through `change_request`
- restore does not bypass audit, approval, or version bookkeeping

## Operational Indicators

Recommended indicators:

- change request success rate
- conflict rate by source type
- drift scan freshness
- reconcile success rate
- restore job success rate
- reveal request volume by environment

Recommended alerting themes:

- repeated reconcile failure
- drift scan lag
- restore failure
- abnormal sensitive reveal volume

## IAM and Least Privilege

Runtime IAM should be split by responsibility and reduced to minimum required permissions.

Examples:

- API runtime should not have broad administrative access to all secret or storage resources
- backup worker should write backup material but not own unrelated config write permissions
- break-glass restore identity should be separately audited and rarely used

## Security Review Notes

The previous design wording around secret reveal was too weak because it only described time-limited access without protocol details. This document replaces that with explicit controls for single-use tokens, no-store responses, in-memory display, and full observability redaction.
