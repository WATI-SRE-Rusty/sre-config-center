# Config Center UI Entry Redesign

Date: 2026-04-16

## 1. Goal

Redesign the Config Center UI entry flow so the product starts from a stable global overview and then drills down through `service -> environment -> config source`.

This redesign replaces the earlier assumption that `Scope Workspace` should be the first-class entry. The new structure separates:

- global situational awareness
- service discovery
- environment selection
- source-specific configuration operations

The result should be a cleaner and more intuitive control-plane product structure before high-fidelity UI work begins.

## 2. Scope

This spec covers:

- top-level information architecture
- `Overview` page structure
- `Workspace` entry model
- `Service Detail` and `Env Board`
- `Env Workspace`
- `View / Edit / Diff Preview` flow for each config source

This spec does not cover:

- backend API shape
- data fetching implementation
- final visual styling system
- actual frontend code

## 3. Design Principles

The redesigned UI should follow these rules:

1. `Overview` is a read-only control-plane snapshot.
2. `Workspace` is the main navigation path into managed objects.
3. Users should enter configuration through `service`, not through a flat `service + env` list.
4. Environment selection should be grouped by `dev / stage / prod` before showing concrete sub-environments.
5. Source-specific operations must happen only after the user has selected a concrete environment.
6. A selected environment should show exactly one source detail at a time.
7. All config sources should use the same page skeleton even when their content models differ.

## 4. Top-Level Information Architecture

The left navigation should contain these global domains:

- `Overview`
- `Workspace`
- `Requests`
- `Drift`
- `Access`

`Restore` is not a first-level entry in this redesign. Restore remains a high-risk secondary flow reachable from request history or source-level history.

## 5. Overview

### 5.1 Purpose

`Overview` is the first page after entering the product. It exists to answer:

- Is the control plane healthy right now?
- What configuration estate is currently under management?

It is intentionally read-only and should not act as a navigation hub.

### 5.2 Interaction Rules

- all cards are display-only
- no metric card navigates to another page
- no editable object appears on this page
- the page should fit within one screen without relying on deep scrolling

### 5.3 Layout

The `Overview` page should use a `1 + 2 + 2` structure:

1. Header
2. Health metrics row
3. Asset metrics row
4. `Operational Summary` panel
5. `Coverage Summary` panel

### 5.4 Header

The header contains:

- page title: `Overview`
- one sentence explaining this is the Config Center global status page
- refresh timestamp

It should not contain search, creation actions, or source-specific controls.

### 5.5 Health Metrics Row

The top metrics row should show four operational indicators:

- `Pending Requests`
- `Open Drift`
- `Failed Actions`
- `Recent Access Events`

Each card should contain:

- one large number
- one short label
- one line of supporting context

No charts, sparklines, or drill-down interactions are included in this version.

### 5.6 Asset Metrics Row

The second metrics row should show four coverage indicators:

- `Managed Services`
- `Total Environments`
- `Config Sources`
- `Secret-Managed Items`

These cards describe managed estate size rather than active operational problems.

### 5.7 Summary Panels

The bottom half of the page contains two summary panels:

- `Operational Summary`
- `Coverage Summary`

`Operational Summary` should contain short textual bullets summarizing current global conditions such as pending approvals, recent failures, or notable access events.

`Coverage Summary` should contain short textual bullets summarizing current platform coverage, such as:

- Cloud Run coverage
- GKE coverage
- Helm values usage
- NFS usage
- Secret-backed configuration usage

## 6. Workspace

### 6.1 Purpose

`Workspace` is the primary navigation entry into managed configuration.

It should not begin at `service + env`. It should begin at the service layer and move downward.

### 6.2 Hierarchy

The workspace path is:

1. `Service List`
2. `Service Detail`
3. `Env Board`
4. `Env Workspace`

This hierarchy is the main object navigation path for the product.

## 7. Service List

### 7.1 Purpose

`Service List` helps users find the correct service before thinking about environments or config sources.

### 7.2 Layout

The page contains:

- page header
- service search
- deployment type filter
- owner/team filter
- single-column service list

### 7.3 Service Row Content

Each service entry should show:

- service name
- deployment type
- owner or team
- environment count
- last change
- brief status summary

The row should act as the entry point into `Service Detail`.

## 8. Service Detail

### 8.1 Purpose

`Service Detail` is a service-level landing page. Its main job is to present the service’s environment groups before any source-specific interaction begins.

### 8.2 Layout

The page contains:

- service header
- service summary strip
- `Env Board`

### 8.3 Header Content

The header shows:

- service name
- deployment type
- owner/team
- last change
- source coverage summary

The only top-right actions are neutral service-level actions:

- `View Requests`
- `Refresh`

No source-level edit or reveal actions appear here.

### 8.4 Env Board

The `Env Board` is grouped into:

- `Dev`
- `Stage`
- `Prod`

Each group is collapsible and contains concrete sub-environments such as:

- `mt-dev`
- `mt-dev-inbox`
- `mt-dev-api`
- `mt-prod`
- `eu-prod`

Each environment row shows:

- env name
- source type summary
- request/drift count
- last updated
- `Open Workspace`

`Dev` is the recommended default expanded group. `Stage` and `Prod` can remain collapsed while still showing counts.

## 9. Env Workspace

### 9.1 Purpose

`Env Workspace` is the first page where users interact with actual config sources.

### 9.2 Layout

It uses three regions:

1. `Env Header`
2. left-side `Config Source List`
3. right-side `Selected Source Detail`

### 9.3 Env Header

The header shows:

- service name
- env name
- deployment type
- owner/team
- last change
- source count

The only top-right actions are:

- `View Requests`
- `Refresh`

### 9.4 Config Source List

The left side is a single-column selector. It is the only source selector on the page.

For Cloud Run, the selector should show:

- `Env Variables`
- `Secret Variables`

For GKE, the selector should show concrete managed source entries such as:

- `Helm Config Section`
- `Kubernetes Secret`
- `Config File`

When the implementation needs to distinguish multiple Helm sections or multiple files, those concrete selectable entries appear here, still within a single-column list.

Technical source names such as `envs_secret` or `fragment` may appear as supporting text, but not as the main user-facing label.

### 9.5 Selected Source Detail

The right side renders exactly one selected source at a time.

Every source detail follows the same template:

- source title
- source description
- source actions
- metadata strip
- current content view
- one short explanatory note

No secondary source cards should be stacked below the selected source detail.

## 10. Source-Specific View Models

### 10.1 Cloud Run `Env Variables`

This source is presented as a plain config block.

Primary actions:

- `View Current`
- `View History`
- `Manage Env Variables`

Supported object operations:

- add variable
- edit selected variable
- delete selected variable

### 10.2 Cloud Run `Secret Variables`

This source is presented as a secret variable table, not as a binding editor.

Columns include:

- environment variable
- generated secret name
- version
- status

Primary actions:

- `View Current`
- `View History`
- `Manage Secret Variables`

Supported object operations:

- add secret variable
- update current value
- delete variable

Product rule:

- adding a secret variable auto-creates the Secret Manager secret from `env + service + key`
- updating a secret variable updates the current secret value

The UI should talk about `secret variables`, not `bindings`.

### 10.3 Helm Config Section

This source is presented as a single managed config block, not as the full values file.

Primary actions:

- `View Current`
- `View History`
- `Manage Config Section`

Supported object operations:

- add key
- edit value
- delete key

### 10.4 Kubernetes Secret

This source is presented as a masked key-value block.

Primary actions:

- `View Current`
- `View History`
- `Manage Secret Values`

Supported object operations:

- add secret key
- update secret value
- delete secret key

### 10.5 NFS Config File

This source is presented as a whole-file config view with masking rules applied to sensitive fields.

Primary actions:

- `View Current`
- `View History`
- `Manage Config File`

Supported object operations:

- add entry
- edit entry
- delete entry

## 11. View / Edit / Diff Preview Flow

All source interactions should stay inside the same `Env Workspace` detail area and move through three states:

1. `View`
2. `Edit`
3. `Diff Preview`

### 11.1 View

This is the default source state. It exists to:

- inspect current values
- choose whether to manage the source

### 11.2 Edit

Clicking `Manage ...` switches the selected source detail into `Edit` mode within the same page.

Edit mode keeps the same contextual shell and only changes the source content area.

Edit mode actions:

- `Cancel`
- `Review Changes`

Optional reset behavior may exist, but `Save Draft` is not required in this version.

### 11.3 Diff Preview

Clicking `Review Changes` switches the source detail into `Diff Preview` mode.

The preview contains:

- source title
- operation summary
- diff block
- bottom action bar

Bottom actions:

- `Back to Edit`
- `Submit for Approval`
- `Direct Apply` for eligible roles

### 11.4 Preview Rules

The preview must:

- show change target clearly
- show add / modify / delete intent
- avoid exposing full sensitive values
- distinguish secret value changes from plain config changes

For Cloud Run secret variables specifically:

- adding a variable should show that a generated secret name will be created
- updating a variable should show that the current secret value will be updated

## 12. High-Fidelity Readiness Criteria

The redesign is ready for high-fidelity UI work once these conditions are accepted:

1. `Overview` is confirmed as a read-only global snapshot.
2. `Workspace` is confirmed as `service -> environment -> source`.
3. `Env Board` grouping by `dev / stage / prod` is accepted.
4. `Env Workspace` is accepted as a single-selector, single-detail page.
5. Each config source has approved action language and object-operation vocabulary.
6. `View / Edit / Diff Preview` is accepted as the common source interaction pattern.

## 13. Known Data Constraint

During brainstorming, attempts to fetch the referenced GitHub configuration files from external repositories returned `404` from the current environment.

Until direct repository access is available, visual design prototypes should use hard-coded realistic data based on:

- confirmed source shapes
- confirmed naming patterns
- confirmed platform-specific rules

They should not claim to be rendering live repository contents.
