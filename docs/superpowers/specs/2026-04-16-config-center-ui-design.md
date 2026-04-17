# WATI Config Center UI Design

> Status: Proposed and approved in brainstorming
> Date: 2026-04-16
> Scope: UI and interaction design only

## 1. Objective

Define the UI design for WATI Config Center based on the current product and technical design.

This document covers:

- product information architecture
- primary page structure
- core user flows
- source-specific interaction behavior
- consistent visual and interaction rules

This document does not define frontend implementation, component code, or visual asset production.

## 2. Design Intent

Config Center should feel like a dedicated control-plane product rather than a generic CRUD admin panel.

The UI should be:

- purpose-built for configuration governance
- visually consistent across all pages
- more readable than a dense SRE console
- more operationally serious than a lightweight consumer admin panel

The target style is a balanced management application:

- professional
- calm
- dense enough for real operations
- structured enough for fast scanning and safe review

## 3. Product Navigation Model

The product uses five top-level navigation areas:

- `Scopes`
- `Requests`
- `Drift`
- `Restore`
- `Access`

These are product domains, not source-type menus.

Source-type differences are expressed inside page content, not in top-level navigation.

## 4. Information Architecture

## 4.1 `Scopes`

This is the primary entry point and the main operating surface.

It is responsible for:

- finding a `service + environment`
- listing the fragments managed under that scope
- entering view, edit, reveal, history, and rollback workflows

`Scopes` contains:

- `Scope List`
- `Scope Workspace`

## 4.2 `Requests`

This is the unified review and action center for governed requests.

It covers:

- configuration change requests
- reveal requests
- secret rotation requests where applicable
- binding-change requests

It answers:

- what is waiting for review
- what is conflicted or failed
- what the current user needs to act on

## 4.3 `Drift`

This is the drift discovery and repair center.

It answers:

- which scopes have drift
- what class of drift was detected
- what repair path is available
- what was already repaired or accepted

## 4.4 `Restore`

This is the controlled recovery center.

It answers:

- what restore jobs exist
- what snapshot or saved state a user may restore from
- what is awaiting approval or execution

## 4.5 `Access`

This is the governance surface for sensitive access behavior.

It covers:

- reveal requests
- recent reveal activity
- reveal-related permissions and visibility rules

## 5. Default User Journey

The default product path is:

1. enter `Scopes`
2. select a `service + environment`
3. enter `Scope Workspace`
4. inspect fragments, values, history, or drift
5. start an edit, reveal, or restore action
6. continue review and execution in `Requests`, `Drift`, or `Restore`

This means:

- `Scopes` is the operational entry point
- `Requests`, `Drift`, and `Restore` are governance and follow-up surfaces

## 6. Scope Workspace

`Scope Workspace` is the most important page in the product.

It should behave as a stable working surface for a single `service + environment` rather than as a dashboard or tab-heavy admin page.

## 6.1 Layout Model

The page is divided into four layers:

1. `Context Bar`
2. `Workspace Summary`
3. `Main Panel`
4. `Activity Rail`

## 6.2 Context Bar

This remains visible at the top of the page.

It includes:

- service name
- environment
- owner or team
- overall health or status summary
- latest change timestamp
- primary actions:
  - `Edit`
  - `Reveal`
  - `Rollback`
  - `Create Request`

The purpose of this bar is to preserve `service + environment` context throughout every workflow.

## 6.3 Workspace Summary

This sits below the context bar and provides a compact operational summary.

Recommended summary cards:

- `Fragments`
- `Pending Requests`
- `Drift`
- `Recent Restore`
- `Masked Values`

This is not a full analytics dashboard. It is a scope-specific action summary.

## 6.4 Main Panel

The main panel uses a two-column structure:

- left: `Fragment Navigator`
- right: `Detail Workspace`

### Left: `Fragment Navigator`

Fragments are grouped by source family:

- Helm Values
- Kubernetes Secrets
- Cloud Run Envs
- Cloud Run Secret Bindings
- Filestore / NFS

Each fragment row shows:

- fragment name
- source type
- small state indicators such as changed, drifted, or masked

The navigator should stay shallow. It should not become a deep resource tree.

### Right: `Detail Workspace`

This is the active working area for the selected fragment.

It supports four modes:

- `View`
- `Edit`
- `History`
- `Diff Preview`

Default mode is `View`.

## 6.5 Activity Rail

This is a narrow right-side rail showing recent activity for the current scope.

It includes:

- recent requests
- recent reveal activity
- recent drift events
- recent restore jobs

The purpose is to give users context without forcing them to leave the workspace.

## 7. Fragment Detail Modes

## 7.1 View Mode

This is the default fragment state.

It should show:

- fragment title
- source metadata
- native content viewer
- optional key outline or anchors for navigation

Rendering rules:

- `plain` values display normally
- `masked` values display as masked
- TL or equivalent privileged users may use `Reveal masked values`
- normal developers see `Request reveal access`

### Cloud Run `envs_secret` Special Case

For Cloud Run `envs_secret`, the default view should not start from raw JSON.

It should start with a binding-centric list:

- environment variable
- secret reference
- version
- actions

Then provide `View Native` for the raw fragment.

## 7.2 Edit Mode

Edit mode should open inside the `Detail Workspace`, not in a modal.

It includes:

- editing banner
- native text editor
- fixed action bar

Action bar:

- `Save Draft`
- `Review Changes`
- `Discard`

Edit behavior:

- only the selected fragment is editable
- masked values render as placeholders such as `<masked:...>`
- TL may reveal and then edit
- normal developers edit against masked placeholders

## 7.3 History Mode

History mode is scoped to the selected fragment, not the entire product.

Each history row should show:

- action type
- actor
- time
- approval state
- source revision or backup summary
- `View Diff`
- `Restore`

### Cloud Run `envs_secret` History Rule

Cloud Run `envs_secret` should separate:

- binding history
- linked secret history

These should not be merged into one undifferentiated timeline.

## 7.4 Diff Preview Mode

This is the final review state before execution or submission.

It shows:

- scope
- fragment
- action type
- redacted diff
- masked field update summary
- approval path

Primary actions depend on role:

- normal developer: `Submit for Approval`
- TL or direct actor: `Direct Apply`

## 8. Requests Page

`Requests` is a unified task center for governed actions.

## 8.1 Layout

- page header
- global filters
- request list
- request detail panel or detail page

## 8.2 Request List

Recommended columns:

- request type
- scope
- fragment
- requester
- current state
- submitted time
- approver or executor summary

Recommended filters:

- state
- request type
- service
- environment
- mine
- awaiting my action

## 8.3 Request Detail

Request detail should be a structured review surface, not just a diff viewer.

It includes:

- request summary
- scope and fragment
- redacted diff
- masked field update summary
- approval chain
- audit timeline
- action buttons

Possible actions:

- `Approve`
- `Reject`
- `Direct Apply`
- `Retry`
- `Open in Scope`

## 9. Drift Page

`Drift` is the investigation and repair center for state mismatch.

## 9.1 Layout

- drift summary cards
- drift list
- investigation panel or detail page

## 9.2 Summary Cards

Recommended cards:

- `Open Drift`
- `High-Risk Drift`
- `Accepted Drift`
- `Repaired Drift`

## 9.3 Drift List

Recommended columns:

- scope
- fragment or source
- drift class
- detected time
- severity
- current status
- owner or assignee

## 9.4 Investigation Panel

This panel should explain the problem before presenting actions.

It includes:

- expected state summary
- observed state summary
- drift class explanation
- affected source
- latest related request
- recommended action

Actions:

- `Create Repair Request`
- `Mark Accepted`
- `Refresh Detection`
- `Open Scope`

## 10. Restore Page

`Restore` is the controlled recovery surface.

It should feel more deliberate and risk-aware than ordinary request handling, without turning into an alarm-heavy or visually aggressive page.

## 10.1 Layout

- restore guidance banner
- restore job list
- restore review panel or detail page

## 10.2 Restore List

Recommended columns:

- scope
- target type
- requested by
- approval state
- execution state
- restore target time or version
- completed time

Recommended target types:

- fragment restore
- binding restore
- linked secret restore

## 10.3 Restore Review Panel

This panel should emphasize what will be restored.

It includes:

- scope
- target fragment or linked secret
- restore source
- target snapshot or saved state
- current state summary
- expected restore result
- risk notice

Actions:

- `Request Restore`
- `Approve Restore`
- `Execute Restore`
- `Open History`

Diff should remain secondary, not primary, in this page.

## 11. Access Page

`Access` is the governance page for reveal activity and sensitive-access policy visibility.

It should include:

- reveal requests
- recent reveal activity
- reveal policy summary
- scope-level access visibility where useful

This is not a raw RBAC administration page. It is a product-facing governance view.

## 12. Source-Specific UI Rules

The product should keep a consistent page skeleton across source types.

Source differences should appear through:

- detail content
- field labels
- available actions

They should not require separate top-level page templates.

## 12.1 Helm Values

- editable unit is a managed fragment such as `configmap[common].data`
- user should never edit the entire values file through the UI
- the UI should present the selected fragment as the working unit

## 12.2 Kubernetes Secret

- editable unit is the secret payload
- the view remains source-native
- masked values follow the same reveal and request behavior as other masked values

## 12.3 Cloud Run `envs`

- editable unit is the `envs` fragment
- the UI can display it in native JSON-oriented form
- it should still use the same workspace layout and review mechanics

## 12.4 Cloud Run `envs_secret`

This is a special UI case.

The product must clearly separate:

- binding operations
- linked secret reveal
- linked secret rotation
- binding restore
- linked secret restore

The default display should be binding-oriented, not raw JSON-oriented.

## 12.5 Filestore / NFS

- editable unit is the registered file or file fragment
- the view should stay text-native
- masking applies before render
- restore operates on the registered file scope

## 13. Visual and Interaction System Rules

Config Center should have its own product identity while remaining consistent in interaction discipline.

## 13.1 Page Tone

The visual tone should be:

- professional
- calm
- controlled
- operationally serious

It should not look like:

- a dark-mode-only SRE terminal clone
- a generic enterprise dashboard
- a lightweight consumer admin tool

## 13.2 Layout Discipline

Use these layout rules across the product:

- fixed page or context headers
- `list + detail` or `navigator + workspace` as primary patterns
- limited use of modals
- high-risk actions positioned in review panels rather than scattered across lists

## 13.3 Core Reusable UI Building Blocks

The product should rely on a small set of recurring building blocks:

- scope selector
- summary card
- status badge
- fragment navigator row
- native text viewer
- diff panel
- approval action bar
- activity timeline

Avoid source-specific component systems that create a fragmented UI language.

## 13.4 State Color Rules

Recommended semantic colors:

- neutral: default information
- blue: in progress or under review
- amber: pending, caution, or drift
- red: failed, blocked, or high risk
- green: completed or repaired

The same semantic mapping should be reused across requests, drift, restore, and access.

## 13.5 Copy Rules

The product should use one shared action vocabulary:

- `Edit`
- `Review Changes`
- `Submit for Approval`
- `Direct Apply`
- `Request Reveal`
- `Reveal`
- `Request Restore`
- `Execute Restore`
- `Open Scope`

Avoid synonyms for the same action in different pages.

## 14. Acceptance Criteria

The UI design is complete when:

- the product has a clear top-level navigation model
- `Scope Workspace` is defined as the main operating page
- `Requests`, `Drift`, `Restore`, and `Access` each have defined purpose and page structure
- Cloud Run `envs_secret` is treated as a special interaction model
- the UI supports masked-value governance without breaking consistency
- consistent layout, color, component, and copy rules are defined

## 15. Out of Scope

This document does not define:

- frontend component implementation
- detailed visual mockups
- production CSS or design tokens
- frontend routing implementation
- API implementation

Those belong in later UI specification or implementation work.
