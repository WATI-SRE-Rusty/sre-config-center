# WATI Config Center CRUD Interactions Design

> Status: Proposed and approved in brainstorming
> Date: 2026-04-16
> Scope: Product and technical design for configuration read and update workflows only

## 1. Objective

Define the backend control logic and user interaction model for WATI Config Center based on real configuration management patterns used by WATI services.

This design is limited to:

- configuration viewing
- controlled updates
- backup and rollback
- secret reveal governance
- source-specific interaction rules

This design explicitly does not cover code implementation.

## 2. Business Background

WATI services run mainly in two modes:

- GKE workloads
- Cloud Run services

Configuration is currently distributed across several systems and formats:

### GKE Sources

1. Filestore-backed configuration files mounted into workloads
2. Helm values files that define `configmap` fragments consumed by workloads
3. Kubernetes `Secret` resources referenced by workloads

### Cloud Run Sources

1. Plain environment variables declared in the repository under `config/<service>/<env>.json`
2. Secret references declared in `envs_secret`, which point to Secret Manager secrets

The examples reviewed in brainstorming confirm several important facts:

- `service + env` is the real management scope
- `env` must support actual names such as `mt-dev-inbox`, `st-stage`, `mt-prod`, `eu-prod`, and similar variants
- many sources are only partially relevant to a service, especially Helm values and Cloud Run configuration files
- Cloud Run `envs_secret` is not just a repo fragment; it is a binding to Secret Manager

Config Center is only a control layer on top of these systems. It is not the source of truth.

## 3. Product Boundary

Config Center must:

- manage configuration at `service + env` scope
- import and register existing sources
- allow viewing of current managed configuration
- allow controlled updates of managed fragments
- keep full resource backups before writes
- support rollback using full resource backup
- provide auditability and governed secret access

Config Center must not:

- create new source systems
- become the source of truth for configuration
- trigger rollout, restart, deployment, or sync operations after a config change
- modify anything beyond the configuration sources themselves

## 4. Governance Model

### 4.1 Change Submission

The default workflow is request-based:

- normal users submit a `change_request`
- approval is required before execution

### 4.2 Direct Apply

Users such as TLs or other decision-makers may have `direct_apply` rights for specific `service + env` scopes.

When they use direct apply:

- approval is skipped
- backup, audit, revision checking, and execution recording still occur

### 4.3 Authorization Scope

Authorization is defined at `service + env` granularity.

A user may have different rights across different scopes.

## 5. Core Model

## 5.1 Managed Scope

The primary unit of management is `service + env`.

Examples:

- `pricing-service@mt-prod`
- `cloud-api-waba-webhook@mt-dev`
- `campaign-service@mt-dev-inbox`

## 5.2 Managed Source

A managed source is an imported existing configuration source attached to a scope.

Supported source types:

- `gke_filestore_file`
- `helm_values_file`
- `k8s_secret_resource`
- `cloudrun_config_file`
- `secret_manager_secret`

## 5.3 Managed Fragment

A managed fragment is the exact editable part of a source.

This is required because many native resources contain more content than the product should expose.

Each fragment must define:

- source locator
- native selector or fragment boundary
- output format
- sensitivity detection rules

## 5.4 Change Request

Every write enters the system through a `change_request`, even when the actor can directly apply it.

The object records:

- actor
- target `service + env`
- target source or fragment
- change type
- approval state
- execution state
- revision checks
- backup references
- audit fields

## 5.5 Backup Snapshot

Before any write to a managed source, Config Center must capture a full backup of the affected native resource.

Rollback restores from this full backup, not from item-level reverse patches.

## 6. Read Model

Config Center uses a hybrid read model:

- users browse configuration using a unified service-centric experience
- the system preserves source-native boundaries and native views

### 6.1 List and Search

At `service + env` level, users can:

- list managed fragments
- search for configuration keys across fragments
- inspect where a value comes from

Search results are only navigational. They do not create item-level edit semantics.

### 6.2 View

Users view configuration fragment by fragment.

Each fragment page shows:

- source type
- native location
- last update metadata
- current content
- sensitivity-aware rendering

The product may derive an outline of keys for navigation, but the authoritative view is still the fragment’s native representation.

## 7. Update Model

Config Center does not perform item-level patch editing. It edits the entire managed fragment.

### 7.1 Editing Principle

Updates happen through a native text editor for the target fragment:

- YAML
- JSON
- dotenv-like text
- raw text file content

The user edits the whole managed fragment, not a single item patch.

### 7.2 Why Fragment-Level Editing

This is required because the source formats differ significantly:

- Helm values fragments are nested inside larger YAML files
- Cloud Run fragments are arrays or maps inside service JSON files
- Kubernetes Secrets are native key-value structures
- NFS files are often plain configuration files

Item-level editing would require a much more complex parsing, patching, and merge model across heterogeneous source types.

### 7.3 Update Flow

For a normal fragment update:

1. Load current fragment
2. Render native text with sensitivity-aware masking
3. User edits the fragment
4. Run syntax validation
5. Show redacted native diff
6. Submit for approval or direct apply
7. Capture full native resource backup
8. Apply write to the source
9. Store execution and audit records

## 8. Rollback Model

Rollback is always full-resource restoration from backup.

### 8.1 Rollback Principle

The user does not review item-level changes to perform rollback.

Instead, the user selects a prior backup snapshot and restores the full native resource.

### 8.2 History Behavior

Rollback creates a new execution record. It does not delete or rewrite history.

## 9. Sensitivity Model

The product uses a simple two-class sensitivity model:

- `plain`
- `masked`

### 9.1 Plain

Plain values are visible and editable as ordinary text.

### 9.2 Masked

Masked values:

- are hidden by default
- can be directly revealed by TL or other authorized direct viewers
- require a reveal request for normal developers

### 9.3 Rendering Rule

When a masked field is not visible to the current user, the editor renders a stable placeholder such as:

```yaml
database:
  password: <masked:database.password>
```

or

```json
{
  "APP_SECRET": "<masked:APP_SECRET>"
}
```

### 9.4 Submission Rule

When a masked placeholder remains unchanged, the current secret value is preserved.

When the placeholder is replaced by new text, the system treats it as a secret update.

## 10. NFS Sensitivity Rules

For NFS-backed files and other YAML or JSON fragments that may contain sensitive values, masked fields are identified through configurable regex-based rules.

These rules apply to:

- field names
- key paths
- naming conventions such as `*_TOKEN`, `*_PASSWORD`, `*_SECRET`, `*_API_KEY`

The purpose is not to infer business semantics perfectly. The purpose is to prevent accidental plaintext exposure in the control plane.

## 11. Concurrency and Conflict Rules

### 11.1 Serialization

Writes are serialized by `service + env`.

At most one write may execute for a given scope at a time.

### 11.2 Drafts

Users may save drafts while another change is running, but they may not execute a second write in the same scope simultaneously.

### 11.3 Revision Check

Before apply, the system re-checks the current native revision of the target source.

If the source changed since the draft was prepared, the change becomes `conflicted`.

### 11.4 Conflict Resolution

The system does not perform automatic three-way merges.

Instead, it:

- preserves the user draft
- reloads the latest source state
- requires a fresh review and re-submit

## 12. Unified Page Model

The product uses the same page model across source types:

### 12.1 Scope Detail Page

Shows all managed fragments for a `service + env`.

### 12.2 Fragment View Page

Shows the current fragment in native form with sensitivity-aware rendering.

### 12.3 Fragment Edit Page

Provides native text editing with masking and syntax validation.

### 12.4 Review Page

Shows redacted native diff and execution mode:

- submit for approval
- direct apply

### 12.5 History and Rollback Page

Shows previous executions, backups, and rollback actions.

## 13. Source-Specific Interaction Rules

## 13.1 Helm Values Fragment

For Helm, the source is a values file, but the managed unit is a fragment inside it.

The reviewed examples show that one values file may contain multiple `configmap` entries, each with its own `data` section.

Therefore:

- the values file is the source
- each `configmap[name].data` is a distinct managed fragment

Examples:

- `configmap[common].data`
- `configmap[api].data`
- `configmap[whatsapp_inbox].data`

View and edit pages only load the selected fragment, not the whole values file.

Review and execution still operate against the native file with fragment-focused diff presentation.

Shared fragments such as `common` may affect multiple workloads, but the product does not add extra warnings beyond audit and diff visibility.

## 13.2 Kubernetes Secret

The managed unit is the full secret content relevant to that resource.

Users edit the secret as native YAML-style content with masking rules applied to sensitive values.

This is still fragment-level editing, but the fragment usually corresponds to the whole secret payload.

## 13.3 Cloud Run `envs`

The managed unit is the `envs` fragment inside a service environment JSON file.

Users view and edit only the `envs` array fragment, not the entire config file.

Review shows native diff for the `envs` fragment.

## 13.4 Cloud Run `envs_secret`

This source is a special case and must be modeled as a composite fragment.

### 13.4.1 Composite Nature

`envs_secret` consists of two linked concerns:

1. the binding fragment in repo:
   - env var name
   - `secret_key_ref.secret`
   - `secret_key_ref.version`

2. the linked Secret Manager secret:
   - real secret value
   - version history
   - reveal and rotation lifecycle

### 13.4.2 Default View

The default page should present a binding-centric list:

- env var name
- referenced secret name
- referenced version
- sensitivity status
- actions

The user can also switch to `View Native` to inspect the repo fragment as raw JSON.

### 13.4.3 Binding Editing

Editing the binding modifies only the repo `envs_secret` fragment.

Allowed binding changes include:

- add binding
- delete binding
- rename env var binding
- change referenced secret
- change referenced version

This path produces repo diff only. It does not directly change secret payload.

### 13.4.4 Linked Secret Reveal

Revealing the real secret value is a separate action on the linked Secret Manager object.

The plaintext must not be injected into the repo JSON editor.

Instead:

- TL or authorized users reveal in a dedicated panel
- normal developers submit a reveal request

### 13.4.5 Linked Secret Rotation

Rotating the real value is also a separate action.

When the binding uses `version: latest`, the recommended flow is:

1. user opens linked secret action
2. user provides new value
3. system backs up current secret state
4. system creates a new Secret Manager version
5. repo fragment remains unchanged
6. execution record is written as a secret rotation event

### 13.4.6 Rollback Separation

Rollback must distinguish:

- binding rollback
- linked secret value rollback

Binding rollback restores the repo fragment backup.

Linked secret rollback restores a prior secret value through Secret Manager version-aware recovery.

## 13.5 NFS File

The managed unit is the full file or registered file fragment.

Users view and edit native text.

Regex-based sensitivity rules apply before rendering content to the user.

Review shows a redacted diff.

Rollback restores the full backed-up native file.

## 14. Review and Audit Rules

The review page always shows a redacted native diff.

The product must never require plaintext secret exposure in order to confirm a change.

Execution records should include:

- actor
- approver if any
- executor
- target scope
- target fragment
- backup reference
- revision metadata
- redacted diff summary

Execution records must not store plaintext secret values.

## 15. Out of Scope

This design does not define:

- API endpoint signatures
- database schema
- package structure
- code implementation
- rollout or deployment actions after source updates

Those belong in later technical planning.
