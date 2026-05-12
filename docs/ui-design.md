# WATI Config Center UI Design

> Version: v1.2
> Date: 2026-04-27
> Status: Design-Complete (derived from working prototype)
> Audience: Product, Design, Frontend Developers, SRE

---

## 1. Purpose

This document is the durable UI and interaction design reference for WATI Config Center.

It defines the product navigation model, primary page structure, design token system, component vocabulary, interaction states, and source-specific rules.

Developers implementing the production frontend must treat this document as the authoritative specification. When the document and the prototype diverge, the prototype is the visual reference; when the prototype and this document diverge on intent, this document wins.

The working prototype lives in `docs/prototypes/config-center-ui/` and is the canonical visual reference for the current interaction flow.

Figures below are PNG exports from that prototype (regenerate with `npm run screenshot:config-center-ui` — see `docs/prototypes/config-center-ui/README.md`).

---

## 2. Product Navigation

Config Center uses **four** top-level navigation areas rendered in a fixed left sidebar:

| Key | Label | Icon | Badge |
|-----|-------|------|-------|
| `overview` | Overview | Grid | — |
| `workspace` | Workspace | Folder | — |
| `requests` | Requests | Inbox | pending count (red) |
| `users` | Users & Roles | Users | — |

Navigation items are product domains. Source-type differences appear inside page content, not in the top-level nav.

The shell visual direction should follow a modern lightweight admin style close to Soybean Admin / Naive UI:

- light, low-saturation background surfaces
- white content cards with soft shadow and rounded corners
- left sidebar + top navigation bar
- breadcrumb and tag-style context navigation inside the top shell
- compact but breathable spacing
- data tables should read like lightweight work surfaces, not heavy enterprise grids

### 2.1 URL Route Structure

```
#/overview
#/workspace
#/workspace/{serviceName}
#/workspace/{serviceName}/{envName}
#/requests
#/requests/{requestId}
#/users
```

Hash-based routing. All segments are `encodeURIComponent`-encoded. Default route on load: `#/overview`.

### 2.1.1 Login Experience

Before a user enters the main shell, the product shows a dedicated login page.

The login page contains:

- product name
- short description
- one primary button: `Continue with Google`
- one helper line: `Only @clare.ai accounts are supported`

No password form, multi-provider picker, or self-service registration is part of v1.

### 2.2 `Overview`

`Overview` is the operational snapshot page.

It shows:

- health metrics: pending requests, view secret requests, rejected requests, approved requests
- asset summary: managed services, environments, sources, secrets
- operational summary and coverage notes

The purpose is to give an SRE arriving at the tool an immediate read on system health.

### 2.3 `Workspace`

`Workspace` is the primary operating domain. It uses a three-level navigation:

**Level 1 — Service List** (`#/workspace`): full-width table of all managed services.

**Level 2 — Service Detail** (`#/workspace/{service}`): grouped environment boards for a selected service, organized by stage (Dev / Stage / Prod).

**Level 3 — Env Workspace** (`#/workspace/{service}/{env}`): source sidebar + one selected source detail for a selected environment.

`Overview` is the read-only first page; workspace pages are the interactive configuration surfaces.

### 2.4 `Requests`

`Requests` is the unified queue for actionable governed requests.

It covers two user-facing request types:

- `Change config`
- `View secret`

Config Center owns this approval state directly. It uses a simple built-in approval flow.

The request detail page must therefore support:

- request metadata inspection (`request_id`, requester role, required approver role)
- direct `Approve` / `Reject` actions in web
- approval rule visibility for the current environment class
- approved/rejected audit metadata after a decision

The built-in policy model is environment-based:

- non-QA `dev`: `TL / SRE / EM` may direct-apply; `Dev` changes require `TL` or `SRE` approval
- `dev` QA environments: only `QA / SRE` may modify; `QA` changes require `SRE` approval
- `stage / prod`: only `TL / SRE / EM` may modify; `SRE` may direct-apply; `TL / EM` changes require `SRE` approval

Request list → request detail is a master–detail pattern within the same page.

### 2.5 `Users`

`Users & Roles` is a first-class top-level page for role assignment review and environment-scoped permission visibility.

Users are created automatically on first Google login. The page is used to review and adjust local roles and scope-based permissions after that first sign-in.

---

## 3. Design Token System

All values below are the authoritative CSS custom property specifications. Implementations must use these exact tokens.

### 3.1 Color Tokens

```css
:root {
  /* Backgrounds */
  --bg:                #F1F5F9;
  --bg-subtle:         #E2E8F0;

  /* Surfaces */
  --surface:           #FFFFFF;
  --surface-raised:    #FFFFFF;
  --surface-muted:     #F8FAFC;
  --surface-hover:     #F1F5F9;

  /* Text */
  --text:              #0F172A;
  --text-secondary:    #334155;
  --muted:             #64748B;
  --muted-light:       #94A3B8;

  /* Borders */
  --border:            #E2E8F0;
  --border-strong:     #CBD5E1;

  /* Brand / Primary (Indigo) */
  --primary:           #4F46E5;
  --primary-hover:     #4338CA;
  --primary-soft:      rgba(79, 70, 229, 0.08);
  --primary-muted:     rgba(79, 70, 229, 0.14);

  /* Accent */
  --accent:            #0EA5E9;

  /* Semantic */
  --success:           #059669;
  --success-soft:      rgba(5, 150, 105, 0.10);
  --warning:           #D97706;
  --warning-soft:      rgba(217, 119, 6, 0.10);
  --danger:            #DC2626;
  --danger-soft:       rgba(220, 38, 38, 0.10);
  --info-soft:         rgba(14, 165, 233, 0.10);

  /* Sidebar (dark surface) */
  --sidebar-bg:        #0F172A;
  --sidebar-surface:   rgba(255, 255, 255, 0.06);
  --sidebar-border:    rgba(255, 255, 255, 0.08);
  --sidebar-text:      #E2E8F0;
  --sidebar-muted:     #94A3B8;
  --sidebar-active:    rgba(79, 70, 229, 0.20);
}
```

**Semantic usage rules:**

| Token | Usage |
|-------|-------|
| `--primary` | Interactive elements: primary buttons, active nav, focus rings, selected states |
| `--success` | Completed, approved, healthy, added items |
| `--warning` | Pending, cautionary, amber indicators |
| `--danger` | Failed, rejected, blocked, high-risk actions |
| `--muted` | Secondary labels, metadata, placeholder text |
| `--border` | Default dividers and card edges |
| `--border-strong` | Hover states, focused card edges |
| `--sidebar-bg` | Sidebar background only — never use elsewhere |

### 3.2 Typography

**Font families:**

```css
font-family: "Inter", -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif;
font-family: "Fira Code", monospace;  /* code, technical content */
```

Inter is used for all interface text. Fira Code is used for: service names, environment names, config keys and values, request IDs, diff content, numeric statistics.

**Type scale:**

| Size | rem | Usage |
|------|-----|-------|
| 11px | 0.6875rem | Eyebrow labels, badges, table column headers, nav section labels, stat subtitles |
| 12px | 0.75rem | Secondary metadata, timestamps, code values in tables, breadcrumb separators |
| 13px | 0.8125rem | Primary content labels, nav item text, service names in lists, action buttons |
| 14px | 0.875rem | Body text, page subtitles, descriptions, summary panel content |
| 15px | 0.9375rem | Section headings (`h2` inside cards) |
| 16px | 1rem | Detail workspace titles (`h3`), request IDs in detail headers |
| 18px | 1.125rem | Scope/service name in context headers, detail panel `h2` |
| 20px | 1.25rem | Stat numbers in `stat-pill` components |
| 22px | 1.375rem | Page `h1` in list pages (Requests, Users & Roles) |
| 24px | 1.5rem | Page `h1` in main pages (Overview, Workspace) |

**Weight usage:**

- `400` — body text, timestamps, secondary metadata
- `500` — nav items, table row primary text, labels
- `600` — section headings, card titles, stat labels
- `700` — page titles, stat numbers, service names

**Letter-spacing and transforms:**

- Eyebrow labels: `font-size: 0.6875rem; font-weight: 600; letter-spacing: 0.06em; text-transform: uppercase`
- Table column headers: `font-size: 0.6875rem; font-weight: 600; letter-spacing: 0.05em; text-transform: uppercase`
- Mode badges (View/Edit/Diff Preview): `font-family: Fira Code; font-size: 0.6875rem; font-weight: 600; letter-spacing: 0.04em; text-transform: uppercase`

**Base settings:**

```css
body {
  font-size: 14px;
  line-height: 1.5;
  -webkit-font-smoothing: antialiased;
}
```

### 3.3 Spacing System

Spacing follows an 8px base grid. Common values:

| Token | Value | Usage |
|-------|-------|-------|
| `0.125rem` | 2px | Tight inline gap (brand text, eyebrow margin) |
| `0.25rem` | 4px | Badge gap, tiny icon spacing |
| `0.375rem` | 6px | Button padding inline, small gaps |
| `0.5rem` | 8px | Standard inline gap, icon gap |
| `0.625rem` | 10px | Card padding (compact), nav item padding |
| `0.75rem` | 12px | Standard card padding, action row gap |
| `1rem` | 16px | Section header padding, page edge (mobile) |
| `1.125rem` | 18px | Detail panel padding |
| `1.25rem` | 20px | Main panel gap, page gap |
| `1.5rem` | 24px | Main content padding |

### 3.4 Border Radius

```css
--radius-xs: 4px;   /* badges, tiny chips */
--radius-sm: 6px;   /* buttons, inputs, nav items, small cards */
--radius-md: 8px;   /* stat cells, diff blocks, preview tables */
--radius-lg: 10px;  /* primary cards, panels, service table */
--radius-xl: 12px;  /* reserved for future use */
```

### 3.5 Shadows

```css
--shadow-sm: 0 1px 2px rgba(0, 0, 0, 0.05);   /* card default */
--shadow-md: 0 4px 12px rgba(0, 0, 0, 0.06);   /* card hover, active */
--shadow-lg: 0 8px 24px rgba(0, 0, 0, 0.08);   /* elevated overlay */
```

### 3.6 Motion

```css
--transition: 180ms ease;
```

Applied to: `background`, `color`, `border-color`, `box-shadow`, `opacity`.

**Never** apply transition to `width`, `height`, `grid-template-columns` in the primary layout — it causes layout thrash.

---

## 4. Shell Layout

### 4.1 App Shell

```
┌──────────────────────────────────────────────────────────────┐
│ .app-shell: grid, 248px | 1fr, min-height: 100vh            │
│ ┌──────────────┐ ┌────────────────────────────────────────┐ │
│ │  .sidebar    │ │ .shell-topbar                         │ │
│ │  light nav   │ │  shell title / search / user actions │ │
│ │              │ │  breadcrumb + tag tabs               │ │
│ │              │ ├────────────────────────────────────────┤ │
│ │              │ │ .app-main-scroll                      │ │
│ │              │ │   .content-frame                      │ │
│ │              │ │   max-width: 1440px                   │ │
│ └──────────────┘ └────────────────────────────────────────┘ │
└──────────────────────────────────────────────────────────────┘
```

### 4.1.1 Pre-Login Shell

The login page does not use the main sidebar shell.

It uses a centered auth layout:

- full-page soft background
- one raised white card
- brand title, short subtitle, and Google sign-in button
- optional small error banner for unsupported account or expired session

### 4.2 Sidebar Structure

```
┌────────────────────┐
│ .brand             │  Brand icon (32×32, primary bg) + "Config Center" h1 + subtitle
│ ──────────────────  │
│ .nav-section       │  "Navigation" label (eyebrow)
│   .nav-list        │  6 nav items
│     .nav-item      │  icon + label + optional badge
│     .nav-item.active│
│ ──────────────────  │
│ .sidebar-footer    │  User avatar + name + role hint (margin-top: auto)
└────────────────────┘
```

**Sidebar behavior:**
- Active nav item: `background: --sidebar-active; color: white`
- Hover: `background: --sidebar-surface; color: --sidebar-text`
- Nav badges (for pending counts): `background: rgba(220,38,38,0.25); color: #FCA5A5; font-family: Fira Code`
- Focus-visible: same style as hover, `outline: none` (custom focus managed by color change)

### 4.3 Topbar User Area

The topbar must show the current signed-in Google identity.

It contains:

- avatar
- display name
- email
- role badge
- `Sign out`

This area is always visible after login and is the only account control in v1.

---

## 5. Page Structure Patterns

### 5.1 Standard Page

```
.page
  .page-header
    div                           ← title + description block
      .eyebrow                    ← optional section hint
      h1
      p                           ← subtitle / context
    .refresh-meta                 ← optional right-aligned meta
  [page body sections]
```

### 5.2 List + Detail Pattern

Used by: Workspace (Level 3), individual source views.

```
.env-workspace-layout: grid, 220px | 1fr
  aside.source-sidebar            ← source type selector
  .source-detail                  ← detail content, mode-aware
```

### 5.3 Navigator + Workspace Pattern

Used by: Workspace Level 2 (service detail environment boards).

```
.page
  .scope-header                   ← service context + badges
  .detail-grid                    ← 3-column stat grid
  [env stage sections]            ← Dev / Stage / Prod sections
    .scope-env-grid               ← auto-fill card grid
      .env-card                   ← environment entry point
```

### 5.4 Table Pattern

Used by: Workspace Level 1 (service list), Requests, and Users & Roles.

```
.service-table / .req-table / .user-table
  .service-list-header / .req-header / .user-header   ← sticky column labels
  [rows]                                               ← clickable or static rows
```

---

## 6. Workspace (Three-Level Navigation)

### 6.1 Level 1 — Service List

Full-width table layout. Service table columns:

| Column | Width | Content |
|--------|-------|---------|
| Icon | 2rem | `cube` icon in primary-soft bg |
| Service | 1fr | `font-family: Fira Code; font-weight: 600` |
| Owner | 10rem | team email, truncated |
| Type | 5.5rem | deployment type badge |
| Stages | 8rem | Dev/Stage/Prod colored dots |
| Envs | 4rem | numeric count |
| Sources | 4.5rem | numeric count |
| Arrow | 1.5rem | chevron, visible on hover only |

Row hover: `background: --surface-hover`. Row click navigates to Level 2.

Service list includes pagination at the bottom of the table surface.

*Prototype — Level 1 (service list):*

![Workspace Level 1 — service table](screenshots/config-center-ui/workspace-list.png)

### 6.2 Level 2 — Service Detail

Shows breadcrumb + service header + 3-column stat grid + grouped environment boards.

**Service header** (`.scope-header`):
- Left: service name (h2, Fira Code), owner · type · env count
- Right: deployment type and owner badges

**Stat grid** (`.detail-grid`, 3 columns):
- Populated env groups / Environments / Total sources

**Environment card grid** (`.scope-env-grid`, `auto-fill, minmax(280px, 1fr)`):

Each `.env-card` shows:
- Environment name (Fira Code, 0.875rem, 600)
- Stage badge (Dev/Stage/Prod)
- Source type badges (subtle primary)
- Source count footnote

Card hover: `border-color: --primary; box-shadow: --shadow-md`.

*Prototype — Level 2 (`whatsapp_inbox` service detail with grouped environment boards):*

![Workspace Level 2 — environment cards for whatsapp_inbox](screenshots/config-center-ui/workspace-whatsapp_inbox.png)

### 6.3 Level 3 — Env Workspace (Source Detail)

Layout: 220px source sidebar + remaining source detail.

**Service header:**
- Title: `{service} / {env}` (Fira Code, 1.125rem, 700)
- Subtitle: stage label + source family count
- Right: "Back to environments" button

**Source Sidebar** (`.source-sidebar`):
- Header: "Sources" eyebrow + "Select a source" label
- List of `.source-selector` buttons, one per source type
- Active state: `border-color: --primary; background: --primary-soft`
- Each selector shows: source type title + item count

**Source Detail** (`.source-detail`):
- Primary modes: View / Edit / Diff Preview / Submitted
- Secondary support states: History / Restore
- Mode badge in top-right of header (color-coded by mode)

*Prototype — Level 3 (env workspace for `whatsapp_inbox` / `mt-dev-analytics`, Helm source in view mode):*

![Workspace Level 3 — source sidebar and detail](screenshots/config-center-ui/workspace-whatsapp_inbox-mt-dev-analytics.png)

---

## 7. Fragment Detail Modes

### 7.1 View Mode (default)

Layout:
```
.source-detail
  .source-detail-header
    div                     ← "Source" eyebrow + h3 title + item count summary
    .mode-badge.mode-view   ← "VIEW" badge (primary/indigo)
  .action-row
    button.primary          ← context-label button (e.g. "Manage Env Variables")
    button                  ← "History"
    button                  ← "Restore"
  [source-specific preview]
```

Rendering rules by source type:
- `envVariables`: key-value table (2 cols: Key / Value), Fira Code
- `secretVariables`: key-value table (3 cols: Key / Value / Secret Manager Name), masked values show `lock icon + ••••••••`
- `helmSections`: grouped YAML textarea blocks, one per configmap section (readonly)
- `kubernetesSecret`: 2-col table (Key / Value), masked values same treatment as secretVariables
- `nfsFile`: file header (name + line count) + full-content readonly textarea

### 7.2 Edit Mode

```
.source-detail
  .source-detail-header
    div                     ← "Editing" eyebrow + h3 + note text
    .mode-badge.mode-edit   ← "EDIT" badge (warning/amber)
  .action-row
    button                  ← "Cancel"
    button.primary          ← "Review Changes"
  .editor-shell
    .editor-hero            ← edit headline + context note
    [inline editor]
```

Edit mode rules:
- `envVariables`: inline table editor, value inputs editable, key column read-only, remove button per row, "+ Add Variable" ghost button
- `secretVariables`: inline table editor (Key / Value / Secret Manager Name), name editable, + Add row
- `helmSections`: multi-section YAML textarea editor, each section independently editable
- `kubernetesSecret`: inline table with input per key, masked placeholder `••••••••`
- `nfsFile`: full textarea editor, masked placeholders preserved as `<masked:key>` strings

**Masked value rule in edit mode**: Unchanged masked placeholder strings (`<masked:...>`) are transmitted as-is and preserve the underlying secret. Only replacing the placeholder with a new plaintext value creates a secret update.

*Prototype — Edit mode (same scope after **Manage …** on the default source):*

![Source detail — Edit mode](screenshots/config-center-ui/workspace-edit-mode.png)

### 7.3 Diff Preview Mode

```
.source-detail
  .source-detail-header
    div                       ← "Review" eyebrow + h3 + preview lead
    .mode-badge.mode-preview  ← "DIFF PREVIEW" badge (danger/red)
  .action-row
    button                    ← "Back to Edit"
    button                    ← "Cancel"
    button.primary            ← "Submit for Approval"
  [change diff view]
```

Diff views by source type:
- `envVariables`, `secretVariables`: `kv-review-table` (3 cols: Key+badge / Current / Change), colored left-border rows
- `helmSections`: YAML diff block per changed section (+ green / - red line-by-line)
- `kubernetesSecret`: `kv-review-table` for key changes
- `nfsFile`: readonly textarea with updated content

**Change row colors:**
- ADD: `background: rgba(5,150,105,0.05); border-left: 3px solid --success`
- UPDATE: `background: rgba(217,119,6,0.05); border-left: 3px solid --warning`
- DELETE: `background: rgba(220,38,38,0.05); border-left: 3px solid --danger`

### 7.4 History Mode

Activated by clicking the "History" button in View mode.

```
.source-detail
  .source-detail-header
    div                      ← "History" eyebrow + h3 + "{n} change events"
    .mode-badge.mode-view    ← "History" badge
  .action-row
    button                   ← "← Back to source"
  .history-list
    .history-item × n
      .history-item-header
        .history-item-meta   ← summary text + "author · date · REQ-xxx badge"
        .history-item-actions
          button.ghost-button  ← "Detail" / "Hide" (toggles inline diff)
          [span if initial]    ← "Initial state" (no button if no changes)
      .history-diff (when expanded)
        [renderKvDiffInline output]
```

Each history entry shows:
- Summary: e.g. "2 keys changed", "1 key added", "Initial state"
- Author first-name (split on `@`), formatted date, linked request badge
- Detail toggle: expands inline diff using the same `kv-diff-add / kv-diff-remove / kv-diff-update` row format as Review Changes

### 7.5 Restore Mode

Activated by clicking the "Restore" button in View mode.

Restore Mode is a secondary support path, not the main approval journey. It reuses the History layout and adds:

1. A `.restore-banner` (amber warning) below the action row.
2. A `button.primary "Restore"` on each non-empty history entry.

The restore action still creates a pending request, but the primary product handoff is the submit-for-approval flow described below.

### 7.6 Submitted Result State

Activated by clicking `Submit for Approval` in Diff Preview.

Submitted Result State is a static confirmation view inside the same source detail flow. It replaces the preview content with a short receipt and approval-path summary instead of dropping back to the default view.

It shows:

1. Request creation confirmation with the generated `request_id`, `status: pending`, and change count
2. Approval route context with `requester_role`, `required_approver_role`, and `approval_rule`
3. A next-step summary that makes it clear the request is waiting for internal approval inside Config Center
5. Actions to `Return to source` or `Open Request`

The prototype seeds the local Requests list with the submitted request so the handoff feels connected even without a backend.

---

## 8. Core Pages

### 8.1 Overview Page

Header: "Control Plane" eyebrow + "Overview" h1 + description + "Updated just now" refresh meta.

**Hero panel** (`.hero-panel`, 2-column: 1fr 0.4fr):
- Left: health metrics grid (2×2), 4 metric cards
- Right: asset stat pills (2×2): Services / Environments / Sources / Secrets

Health metric cards:

| Metric | Token | State label |
|--------|-------|-------------|
| Pending Requests | `--warning` (warn class) | Awaiting approval |
| View Secret Requests | `--primary` (info class) | Sensitive access queue |
| Rejected Requests | `--danger` (danger class) | Returned for revision |
| Approved Requests | default | Completed review decisions |

**Summary row** (2-column): Operational Summary + Coverage panels.

*Prototype:*

![Overview page](screenshots/config-center-ui/overview.png)

### 8.2 Requests Page

**List view:**

```
.page-container
  .page-header          ← title + lightweight inbox badge
  .summary-strip        ← Pending approval / View secret / Rejected / Approved
  .req-section
    .req-section-title  ← "Request list" + helper description
    .req-table
      .req-header      ← column labels
      [.req-row]       ← clickable, navigates to detail
    .table-pagination
```

Request table columns: ID / Target / Type / Source / Changes / Submitter / Date / Status / Arrow

The list page is an approval inbox, not a neutral audit table. It should make both request kinds visible:

- `Change config`
- `View secret`

All request lists include pagination.

*Prototype — list:*

![Requests — list](screenshots/config-center-ui/requests-list.png)

**Detail view:**

```
.page-container
  .page-breadcrumb        ← "← Requests / REQ-039"
  .req-review-layout      ← 2-column review surface
    .req-main-column
      .req-detail-header  ← ID, target/source badges, submitter, final decision metadata
      .req-changes-section
        h3 "Changes"
        [diff table by source type]
    .req-side-column
      .req-decision-panel ← "Approval status" flow + action buttons
```

Status badge colors: pending → warn, approved → success, rejected → danger. The request type badge is separate from the status badge.

The right decision panel no longer duplicates request metadata. It exists only to show the approval flow:

- `Submitted`
- `Approval rule`
- `Pending reviewer` / `Approved` / `Rejected`

Each node has:

- state dot
- node badge
- actor/time metadata
- explanatory note

`Approve / Reject` remain pinned at the bottom of the right rail for pending requests only.

Rejection reason is displayed inline in the left header area when present.

*Prototype — detail (`REQ-039`):*

![Requests — detail for REQ-039](screenshots/config-center-ui/requests-req-039.png)

### 8.3 Users Page

```
.page-container
  .page-header              ← title + access-control badge
  .summary-strip            ← Active users / Role groups / Env policies
  .page-action-row          ← search + refresh + invite
  .req-section
    .req-section-title      ← "User list"
    .user-table
      .user-header
      [.user-row]
    .table-pagination
```

**User row columns:** Identity / Role / Team / Status / Email / Last Active / Actions

**User avatar** (32×32, `--radius-sm`): initials, color by role:
- TL: `--primary`
- SRE: `--success`
- EM: `--accent`
- QA: `--warning`
- Dev: `--muted`

**Role badge classes:**
- TL: `subtle` (primary/indigo)
- SRE: `success`
- EM: `info`
- QA: `warn`
- Dev: (default/neutral)

The page does not split the list by role. Role ownership is shown inline in the table, and the search bar filters by user, email, team, or role.

All user lists include pagination.

*Prototype:*

![Users page](screenshots/config-center-ui/users.png)

**Additional SSO fields:**

- `Created From` (`google_sso`)
- `Last Login`
- `Permission Summary`

### 8.4 Login Page

The login page is a standalone entry page shown when no valid session exists.

Layout:

- centered auth card
- product title and short subtitle
- one primary Google sign-in button
- one small support line for company-account-only access

Error states:

- unsupported account: `Please sign in with your @clare.ai account.`
- expired session: `Your session has expired. Please sign in again.`

After successful login:

- if this is the first login, the user is created automatically with role `dev`
- the user enters the main shell with default read-only access
- high-privilege actions remain hidden or disabled until granted in `Users & Roles`

---

## 9. Source-Specific UI Rules

### 9.1 Helm Values (`helmSections`)

- Editable unit: a managed configmap section (e.g. `configmap[common].data`)
- Users never edit the full values file
- View: grouped readonly YAML textareas, one block per section, with key count
- Edit: same YAML textarea blocks become editable, one section at a time is marked "last edited"
- Diff Preview: only changed sections appear, using a line-level YAML diff block

### 9.2 Kubernetes Secret (`kubernetesSecret`)

- Editable unit: the secret key-value payload
- View: 2-col table (Key / Value), masked values show `lock + ••••••••`
- Edit: same table with password-style inputs, rows can be added or removed
- Masked values in edit mode render as empty inputs with `••••••••` placeholder

### 9.3 Cloud Run `envVariables`

- Editable unit: the Cloud Run environment variables block
- View: 2-col table (Key / Value) in Fira Code
- Edit: value cells become inputs, rows can be added or removed
- Diff Preview: `kv-review-table` (Key+badge / Current / Change)

### 9.4 Cloud Run `secretVariables`

- Editable unit: the Cloud Run secret variable bindings
- View: 3-col table (Key / Value / Secret Manager Name)
- Edit: 4-col table adds delete button; value and name are editable; generated secret name is computed as `{env}-{varName}-latest` and shown read-only
- Diff Preview: 4-col `kv-review-table` including Secret Manager Name column

### 9.5 NFS File (`nfsFile`)

- Editable unit: the registered config file
- View: file header (name + line count) + full-content readonly textarea (`min-height: 320px`)
- Edit: same textarea becomes editable, `<masked:key>` placeholders preserved
- Diff Preview: updated full-content textarea with the full file shown

---

## 10. Component Vocabulary

### 10.1 Badge (`.badge`)

Inline status label. Variants:

| Class | Background | Border | Text |
|-------|-----------|--------|------|
| (default) | `--bg` | transparent | `--text-secondary` |
| `.subtle` | `--primary-soft` | `rgba(79,70,229,0.15)` | `--primary` |
| `.warn` | `--warning-soft` | `rgba(217,119,6,0.2)` | `--warning` |
| `.danger` | `--danger-soft` | `rgba(220,38,38,0.2)` | `--danger` |
| `.success` | `--success-soft` | `rgba(5,150,105,0.2)` | `--success` |
| `.kv-update` | `--warning-soft` | `rgba(217,119,6,0.2)` | `--warning` |

Specs: `padding: 0.125rem 0.4375rem; border-radius: --radius-xs; font-size: 0.6875rem; font-weight: 600`.

### 10.2 Mode Badge (`.mode-badge`)

Used in source detail header to indicate current edit mode.

| Class | Background | Text |
|-------|-----------|------|
| `.mode-view` | `--primary-soft` | `--primary` |
| `.mode-edit` | `--warning-soft` | `--warning` |
| `.mode-preview` | `--danger-soft` | `--danger` |

Specs: `font-family: Fira Code; font-size: 0.6875rem; font-weight: 600; text-transform: uppercase; letter-spacing: 0.04em`.

### 10.3 Buttons

**Primary (`.primary`):**
- `background: --primary; color: #fff; border: 1px solid --primary`
- Hover: `background: --primary-hover; border-color: --primary-hover`

**Default button:**
- `background: --surface; border: 1px solid --border; color: --text`
- Hover: `background: --bg; border-color: --border-strong`

**Danger button (`.danger-btn`):**
- `background: transparent; border: 1px solid --danger; color: --danger`
- Hover: `background: --danger-soft`

**Ghost button (`.ghost-button`):**
- `background: transparent; border: 1px dashed --border; color: --muted`
- Hover: `color: --primary; border-color: --primary`

**Back button (`.back-button`):**
- Like default but with `--text-secondary` color
- Hover: `color: --primary; border-color: --primary`

**Icon button (`.icon-btn`, 24×24):**
- Default: transparent, `--muted` text
- Hover: `color: --danger; border-color: --danger; background: --danger-soft`

All buttons: `padding: 0.4375rem 0.75rem; border-radius: --radius-sm; font-size: 0.8125rem; font-weight: 500; transition: --transition`.

### 10.4 Card (`.card`, `.detail-panel`, `.summary-panel`)

Default card:
- `border: 1px solid --border; border-radius: --radius-lg; background: --surface; box-shadow: --shadow-sm`

Hover-interactive card (`.service-card`, `.env-card`):
- Default: `border: 1px solid --border`
- Hover/focus: `border-color: --border-strong; box-shadow: --shadow-md`
- Active/selected: `border-color: --primary; box-shadow: 0 0 0 1px --primary, --shadow-md`

### 10.5 Metric Card (`.metric-card`)

- `display: flex; flex-direction: column; gap: 0.25rem; padding: 0.875rem`
- Label: `0.6875rem, --muted, 500`
- Value: `1.5rem, Fira Code, 700, letter-spacing: -0.04em`
- Sub-label: `0.75rem, --muted-light`
- Color modifier classes: `.warn` (value in `--warning`), `.danger` (value in `--danger`), `.info` (value in `--primary`)

### 10.6 Stat Pill (`.stat-pill`)

- `display: flex; flex-direction: column; gap: 0.125rem; padding: 0.75rem`
- Label: `0.6875rem, --muted, 500`
- Value: `1.25rem, Fira Code, 700, letter-spacing: -0.03em`

### 10.7 Breadcrumb (`.breadcrumb`)

```
Workspace / whatsapp_inbox / mt-dev-analytics
```

- Items are `<ol>` with `/` separator from CSS `::before`
- Non-last items are `<button>` with `color: --primary`
- Last item: `<span class="current">` with `color: --text; font-weight: 600`
- Separator: `color: --border-strong`

### 10.8 Eyebrow Label (`.eyebrow`)

- `font-size: 0.6875rem; font-weight: 600; letter-spacing: 0.06em; text-transform: uppercase; color: --muted`
- Used above headings to provide section context. Never used alone.

### 10.9 Stage Dot (`.stage-dot`)

- `padding: 0.125rem 0.375rem; border-radius: 3px; font-size: 0.625rem; font-weight: 600`
- `.dev`: green-15%, green text
- `.stage`: amber-15%, amber text
- `.prod`: red-15%, red text
- `.empty`: muted-10%, muted text, opacity 0.5

### 10.10 KV Diff Table (inline diff, `.kv-diff-table`)

Used on list-level diff displays where needed.
- 3 columns: sign / key / value
- ADD rows: `rgba(5,150,105,0.06)` bg, `+` sign in success
- REMOVE rows: `rgba(220,38,38,0.05)` bg, `−` sign in danger

### 10.11 KV Review Table (`.kv-review-table`)

Used on Diff Preview and Request Detail.
- 3–4 columns: Key+badge / Current / Change / (Secret Name)
- Same left-border coloring as change rows (ADD/UPDATE/DELETE)
- Current column shows existing value; Change column shows new value or "deleted" text

### 10.12 Diff Block (`.diff-block`, YAML line diff)

Used on Helm sections preview.
- `font-family: Fira Code; font-size: 0.75rem; line-height: 1.6`
- ADD lines: green bg `rgba(5,150,105,0.08)`, text `#047857`, prefix `+`
- REMOVE lines: red bg `rgba(220,38,38,0.07)`, text `--danger`, strikethrough, prefix `-`, opacity 0.8
- Context lines: `--muted`

---

## 11. Interaction States

### 11.1 Loading States

| Context | Behavior |
|---------|----------|
| Service detail loading | `empty-state` with service name h2 + "Loading service details..." |
| Initial data load failure | Full-page error state with `empty-state` + "Data unavailable" + error message |
| Service detail load error | Error panel with `summary-panel` + "Load error" h2 + error message |

No skeleton loaders or spinners. Empty state panels are the loading indicator.

### 11.2 Empty States

Every empty state uses `.empty-state` (centered, `min-height: 20rem`, `text-align: center`).

| Context | Icon | h2 | p |
|---------|------|----|---|
| No service selected | `cube` | "Select a service" | "Choose a managed service from the list..." |
| Service loading | `cube` | `{service name}` | "Loading service details..." |
| No env selected | — | "Select an environment" | "Choose an environment from the board above." |
| No source in env | — | "No source selected" | "This environment has no source families..." |
| No source selected in workspace | — | "No source selected" | "Select a source from the sidebar." |
| Empty environment group | `.empty-group` (dashed border) | — | "No environments configured" |

Compact variant (`.empty-state.compact`): `min-height: auto; padding: 1.25rem`. Used for inline empty states within panels.

### 11.3 Error States

- Load errors: surface inside a `summary-panel` with "Load error" label
- Rejection reasons: `--danger-soft` background panel inline in request detail
- Unsupported login domain: return to login card with a clear error banner
- Expired session: return to login card with an expiration message
- Unauthorized actions inside the shell: show disabled states or permission text, not a broken page shell

### 11.4 Success / Confirmation States

Approved requests show: approved-by line + approval timestamp. Pending requests show an approval-flow rail plus in-page approval controls. Rejected requests show approver, timestamp, and rejection reason inline.

### 11.5 Interaction Feedback

| Trigger | Visual Feedback |
|---------|----------------|
| Hovering a row | `background: --surface-hover` |
| Hovering a card | `border-color: --border-strong; box-shadow: --shadow-md` |
| Selecting a card | `border-color: --primary; box-shadow: 0 0 0 1px --primary, --shadow-md` |
| Hovering a row with arrow | Arrow chevron becomes visible (`opacity: 0` → `opacity: 1`) |
| Focusing an input | `border-color: --primary; box-shadow: 0 0 0 2px --primary-soft` |
| Active nav item | `background: --sidebar-active; color: #fff; icon color: #A5B4FC` |

---

## 12. Visual and Interaction System Rules

### 12.1 Page Tone

Config Center should have the visual tone of a professional management application with a modern Soybean Admin / Naive UI-like lightness:

- Calm, controlled, operationally serious
- Low-saturation backgrounds and restrained theme color usage
- White cards on soft gray canvas
- Data-dense but never cluttered
- Light admin shell instead of a heavy enterprise console

It must not look like:
- A dark-mode-only SRE terminal clone
- A heavy legacy admin with thick borders and crowded tables
- A lightweight consumer admin tool

### 12.2 Layout Discipline

- Fixed sidebar, never collapsible in the current scope
- `list + detail` or `navigator + workspace` as primary patterns
- No modals for edit or review workflows — these happen inline within `.source-detail`
- High-risk actions (Approve, Reject, Direct Apply) are positioned in review panels or detail headers, never scattered in list rows
- No floating action buttons

### 12.3 Typography Discipline

- Service names, environment names, config keys, request IDs, stat numbers: always Fira Code
- Never mix Inter and Fira Code within the same label
- Body text (descriptions, summaries): Inter
- Eyebrow labels are always uppercase; never capitalize body text via CSS

### 12.4 Color Discipline

- Never use `--danger` for neutral actions
- Never use `--primary` decoratively (e.g. as an accent on chart bars)
- `--sidebar-bg` is exclusive to the sidebar — do not use elsewhere
- Badge colors must match their semantic meaning: pending = warn, rejected = danger, approved = success

### 12.5 Shared Action Vocabulary

Use these exact labels consistently across all pages. Do not introduce synonyms.

| Action | Label |
|--------|-------|
| Enter edit mode | `Edit` (button) or `Manage {Source Type}` (context button in view mode) |
| Submit changes for approval | `Submit for Approval` |
| Apply without approval | `Direct Apply` |
| Request secret viewing | `Request View Secret` |
| View a secret value (privileged) | `View Secret` |
| Initiate a restore from history | `Restore` (inline button on each history entry in Restore Mode) |
| Open the workspace | `Open Workspace` |
| Go back from preview | `Back to Edit` |
| Discard changes | `Cancel` |
| Proceed to diff preview | `Review Changes` |
| Approve a request (including rollback requests) | `Approve` |
| Reject a request | `Reject` |

### 12.6 Source Type Display Labels

| Internal key | Display title | Short label |
|---|---|---|
| `envVariables` | Cloud Run Env Variables | Env variables |
| `secretVariables` | Cloud Run Secret Variables | Secret variables |
| `helmSections` | Helm ConfigMaps | Helm configmaps |
| `kubernetesSecret` | Kubernetes Secret | Kubernetes Secret |
| `nfsFile` | NFS Config File | NFS config file |

---

## 13. Responsive Behavior

### 13.1 Breakpoints

| Breakpoint | Changes |
|-----------|---------|
| `≤ 1100px` | Metric grid: 4→2 cols; workspace layout: 320px→280px; summary row / hero panel: 2→1 col; detail grid / env board: 3→2 cols; role stat row / permissions grid: 4→2 cols |
| `≤ 860px` | Sidebar stacks above main (grid becomes `1fr`); sidebar `border-right` → `border-bottom`; `app-main` padding reduces, `max-height: none`; workspace and env-workspace layout: 2→1 col; metric grid / detail grid / service meta / env board: all become 1 col; page headers / action rows: `flex-direction: column; align-items: flex-start`; timeline rows / change rows: 1 col |

### 13.2 Mobile Design Principles

On mobile (≤ 860px):
- The sidebar becomes a top navigation bar
- All multi-column layouts collapse to single column
- Table layouts on Requests and Users maintain horizontal scrolling within their list surfaces (`overflow-x: auto`)
- Touch targets for buttons and nav items must be at least 44px tall
- Action rows wrap with `flex-wrap: wrap`

The product is primarily a desktop management tool. Mobile is a read-and-approve use case, not the primary workflow.

---

## 14. Accessibility Requirements

### 14.1 Keyboard Navigation

- All interactive elements are reachable by `Tab`
- Focus-visible state: elements using hover-based visual feedback must also show it on `:focus-visible` (not just hover)
- Nav items, service cards, env cards, request rows, source selector buttons: all use `button` elements, not `div[onclick]`
- Breadcrumb navigation items are `button` elements

### 14.2 ARIA

- Primary navigation: `role="navigation" aria-label="Primary"` on nav list
- Tables where column headers exist: header cells should be associated with data cells
- Icon-only buttons: must include `title` attribute as accessible label

### 14.3 Contrast

- Body text (`--text` on `--surface`): `#0F172A` on `#FFFFFF` — contrast ratio > 15:1
- Secondary text (`--text-secondary`): `#334155` on `#FFFFFF` — contrast ratio > 8:1
- Muted text (`--muted`): `#64748B` on `#FFFFFF` — contrast ratio ~4.6:1 (passes AA for normal text)
- Never use `--muted-light` (`#94A3B8`) for body text — it fails AA contrast at small sizes
- Sidebar text (`--sidebar-text` `#E2E8F0` on `--sidebar-bg` `#0F172A`) — contrast ratio > 12:1

### 14.4 Semantic HTML

- Page sections use `<section>`, `<article>`, `<aside>`, `<header>`, `<nav>` appropriately
- Each page has a single `<h1>`; sections use `<h2>`; detail sub-sections use `<h3>`
- Lists of items use `<ul>` or `<ol>` where appropriate
- Use `<code>` for inline config values and key names in prose

---

## 15. Not In Scope

This document does not define:

- Frontend component library implementation (React, Vue, etc.)
- Production CSS architecture (CSS Modules, Tailwind, etc.)
- Frontend routing implementation (React Router, Next.js, etc.)
- API contracts or payload shapes
- Backend logic for approval workflows
- Google Cloud console setup steps
- Real-time updates or WebSocket connections
- Infinite scroll
- Advanced filtering beyond the implemented user search and built-in list pagination
- Notification or toast system
- Dark mode

---

## 16. Acceptance Criteria

The UI design is complete when all of the following are satisfied:

- The product has a clear 4-item top-level navigation model (Overview, Workspace, Requests, Users & Roles)
- A dedicated Google login page exists outside the main app shell
- All design tokens (color, typography, spacing, radius, shadow, motion) are defined and used consistently
- `Workspace` three-level navigation (Service List → Service Detail → Env Workspace) is implemented
- All five source types have correct View / Edit / Diff Preview mode rendering
- History Mode and Restore Mode (secondary support path) are implemented in the Env Workspace source detail
- Submitted Result State is shown after `Submit for Approval` and preserves the approval-path handoff
- Clicking "Submit for Approval" produces a same-page pending receipt with built-in approval context
- `Requests` and `Users & Roles` pages match the layout and component specs in this document
- The topbar user area shows current Google identity and supports sign-out
- All interaction states (loading, empty, error, active, hover, focus) are covered
- Responsive behavior is correct at both ≤1100px and ≤860px breakpoints
- Keyboard navigation works for all interactive elements
- No element with interactive behavior is missing a `:focus-visible` style
- Action vocabulary matches the shared label table exactly — no synonyms

---

## Appendix A: Design Review Status

| Pass | Dimension | Score After Review |
|------|-----------|-------------------|
| 1 | Information Architecture | 10/10 |
| 2 | Interaction State Coverage | 9/10 |
| 3 | User Journey | 8/10 |
| 4 | AI Slop Risk | 9/10 |
| 5 | Design System Alignment | 10/10 |
| 6 | Responsive & Accessibility | 9/10 |
| 7 | Unresolved Decisions | None — all major decisions resolved |

**Overall: 9/10 → design-complete.**

Run `/design-review` after implementation for visual QA against the prototype.
