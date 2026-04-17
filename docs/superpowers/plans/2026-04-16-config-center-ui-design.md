# Config Center UI Design Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Create a durable UI design document for Config Center and connect it cleanly to the existing technical design so UI interaction guidance is easy to find before frontend implementation begins.

**Architecture:** Add a new root-level documentation file at `docs/ui-design.md` as the durable UI and interaction design reference. Keep `docs/tech-design.md` as the implementation-preparation system design, and add only a light cross-reference so the two documents remain distinct but discoverable.

**Tech Stack:** Markdown documentation, Git

---

### Task 1: Verify current documentation baseline and target write set

**Files:**
- Create: `/Users/gx.yao/Desktop/WATI/Github/SRE/wati-config-center/docs/ui-design.md`
- Modify: `/Users/gx.yao/Desktop/WATI/Github/SRE/wati-config-center/docs/tech-design.md`
- Reference: `/Users/gx.yao/Desktop/WATI/Github/SRE/wati-config-center/docs/superpowers/specs/2026-04-16-config-center-ui-design.md`

- [ ] **Step 1: Confirm current docs inventory and verify that `docs/ui-design.md` does not already exist**

Run:

```bash
find /Users/gx.yao/Desktop/WATI/Github/SRE/wati-config-center/docs -maxdepth 3 -type f | sort
```

Expected:

- includes `/Users/gx.yao/Desktop/WATI/Github/SRE/wati-config-center/docs/prd.md`
- includes `/Users/gx.yao/Desktop/WATI/Github/SRE/wati-config-center/docs/tech-design.md`
- includes `/Users/gx.yao/Desktop/WATI/Github/SRE/wati-config-center/docs/superpowers/specs/2026-04-16-config-center-ui-design.md`
- does not include `/Users/gx.yao/Desktop/WATI/Github/SRE/wati-config-center/docs/ui-design.md`

- [ ] **Step 2: Re-read the approved UI design spec**

Run:

```bash
sed -n '1,340p' /Users/gx.yao/Desktop/WATI/Github/SRE/wati-config-center/docs/superpowers/specs/2026-04-16-config-center-ui-design.md
```

Expected:

- confirms the durable document needs to cover navigation, information architecture, `Scope Workspace`, `Requests`, `Drift`, `Restore`, `Access`, source-specific UI rules, and visual system rules

- [ ] **Step 3: Inspect the current technical design to decide where a single cross-reference should be added**

Run:

```bash
sed -n '1,120p' /Users/gx.yao/Desktop/WATI/Github/SRE/wati-config-center/docs/tech-design.md
```

Expected:

- identifies a natural location in the overview for a short note that UI interaction behavior is documented separately in `docs/ui-design.md`

### Task 2: Create the durable UI design document

**Files:**
- Create: `/Users/gx.yao/Desktop/WATI/Github/SRE/wati-config-center/docs/ui-design.md`

- [ ] **Step 1: Create `docs/ui-design.md` with a durable document header and scope**

Add this header and framing:

```md
# WATI Config Center UI Design

> Version: v1.0
> Date: 2026-04-16
> Status: Draft
> Audience: Product, Design, Frontend, and SRE

## 1. Purpose

This document defines the UI and interaction design for WATI Config Center. It translates the product and technical design into a durable interface model that can guide wireframes, frontend planning, and later visual implementation.

This document defines page structure, navigation, interaction flows, source-specific UI behavior, and consistent visual and interaction rules. It does not define frontend implementation or component code.
```

- [ ] **Step 2: Add the top-level product navigation and information architecture**

Add sections that capture this structure:

```md
## 2. Product Navigation Model

The product uses five top-level navigation areas:

- `Scopes`
- `Requests`
- `Drift`
- `Restore`
- `Access`

These are product domains, not source-type menus.

## 3. Information Architecture

### 3.1 `Scopes`

Primary entry point for selecting a `service + environment` and entering the working surface for fragments, history, reveal, and restore workflows.

### 3.2 `Requests`

Unified review and action center for governed requests.

### 3.3 `Drift`

Discovery and repair center for detected mismatch.

### 3.4 `Restore`

Controlled recovery center for restore jobs and restore review.

### 3.5 `Access`

Governance surface for reveal activity and sensitive-access behavior.
```

- [ ] **Step 3: Add the `Scope Workspace` page as the core operating surface**

Add sections that cover:

```md
## 4. Scope Workspace

`Scope Workspace` is the primary operating page for a single `service + environment`.

### 4.1 Layout Model

The page is organized into:

1. `Context Bar`
2. `Workspace Summary`
3. `Main Panel`
4. `Activity Rail`

### 4.2 Context Bar

Includes service name, environment, owner/team, high-level status, latest change time, and primary actions such as `Edit`, `Reveal`, `Rollback`, and `Create Request`.

### 4.3 Main Panel

The main panel uses:

- `Fragment Navigator` on the left
- `Detail Workspace` on the right

Fragments are grouped by source family:

- Helm Values
- Kubernetes Secrets
- Cloud Run Envs
- Cloud Run Secret Bindings
- Filestore / NFS

The detail area supports:

- `View`
- `Edit`
- `History`
- `Diff Preview`
```

- [ ] **Step 4: Add the remaining core pages and source-specific interaction rules**

Add sections that cover:

```md
## 5. Requests Page

Define the request list, filters, and request detail review surface.

## 6. Drift Page

Define drift summary cards, drift list, and investigation panel.

## 7. Restore Page

Define restore job list, restore review panel, and restore actions.

## 8. Access Page

Define reveal requests, recent reveal activity, and access-governance visibility.

## 9. Source-Specific UI Rules

### Helm Values

Users work on managed fragments such as `configmap[common].data`, not the full values file.

### Kubernetes `Secret`

Users work on the secret payload in source-native form.

### Cloud Run `envs`

Users work on the `envs` fragment in JSON-oriented form.

### Cloud Run `envs_secret`

The UI must distinguish binding actions from linked-secret reveal, rotation, and restore actions. The default display is binding-oriented rather than raw JSON-oriented.

### Filestore / NFS

Users work on the registered file or file fragment in text-native form, with masking applied before render.
```

- [ ] **Step 5: Add visual and interaction system rules**

Add a section with this substance:

```md
## 10. Visual and Interaction System Rules

The UI should feel like a balanced management application:

- professional
- calm
- operationally serious
- structured for fast scanning and safe review

Shared layout rules:

- fixed page or context headers
- `list + detail` or `navigator + workspace` as primary patterns
- limited modal usage
- high-risk actions surfaced in review panels, not scattered in lists

Shared semantic colors:

- neutral
- blue
- amber
- red
- green

Shared action vocabulary:

- `Edit`
- `Review Changes`
- `Submit for Approval`
- `Direct Apply`
- `Request Reveal`
- `Reveal`
- `Request Restore`
- `Execute Restore`
- `Open Scope`
```

- [ ] **Step 6: Re-read the full durable UI design document**

Run:

```bash
sed -n '1,360p' /Users/gx.yao/Desktop/WATI/Github/SRE/wati-config-center/docs/ui-design.md
```

Expected:

- the doc reads as a durable UI design reference
- the main pages and source-specific rules are all present
- the document stays at UI and interaction design level rather than frontend implementation

- [ ] **Step 7: Commit the new UI design document**

Run:

```bash
git add /Users/gx.yao/Desktop/WATI/Github/SRE/wati-config-center/docs/ui-design.md
git commit -m "docs: add config center ui design"
```

Expected:

- one commit containing the durable UI design document

### Task 3: Add a minimal cross-reference from technical design

**Files:**
- Modify: `/Users/gx.yao/Desktop/WATI/Github/SRE/wati-config-center/docs/tech-design.md`

- [ ] **Step 1: Add a short cross-reference near the overview**

Add a short paragraph in `docs/tech-design.md` after the overview introduction with this substance:

```md
The UI and interaction model for these workflows is documented separately in `docs/ui-design.md`. This document remains focused on backend interface semantics, workflow state transitions, and approval or permission rules.
```

- [ ] **Step 2: Re-read the edited introduction to verify the boundary remains clean**

Run:

```bash
sed -n '1,40p' /Users/gx.yao/Desktop/WATI/Github/SRE/wati-config-center/docs/tech-design.md
```

Expected:

- the cross-reference is visible
- `tech-design.md` still reads as a technical design document

- [ ] **Step 3: Commit the cross-reference update**

Run:

```bash
git add /Users/gx.yao/Desktop/WATI/Github/SRE/wati-config-center/docs/tech-design.md
git commit -m "docs: link technical and ui design docs"
```

Expected:

- one commit containing only the cross-reference change

### Task 4: Validate final documentation consistency

**Files:**
- Verify: `/Users/gx.yao/Desktop/WATI/Github/SRE/wati-config-center/docs/ui-design.md`
- Verify: `/Users/gx.yao/Desktop/WATI/Github/SRE/wati-config-center/docs/tech-design.md`

- [ ] **Step 1: Confirm the new durable UI design doc exists and is discoverable**

Run:

```bash
find /Users/gx.yao/Desktop/WATI/Github/SRE/wati-config-center/docs -maxdepth 2 -type f | sort
```

Expected:

- includes `/Users/gx.yao/Desktop/WATI/Github/SRE/wati-config-center/docs/ui-design.md`
- includes `/Users/gx.yao/Desktop/WATI/Github/SRE/wati-config-center/docs/tech-design.md`

- [ ] **Step 2: Verify key UI design topics are present**

Run:

```bash
rg -n 'Scope Workspace|Requests Page|Drift Page|Restore Page|Access Page|Cloud Run `envs_secret`|Visual and Interaction System Rules' /Users/gx.yao/Desktop/WATI/Github/SRE/wati-config-center/docs/ui-design.md
```

Expected:

- matches for each of the major UI design sections

- [ ] **Step 3: Run a placeholder scan across the durable docs**

Run:

```bash
rg -n 'T[O]DO|TB[D]|xx[x]' /Users/gx.yao/Desktop/WATI/Github/SRE/wati-config-center/docs/ui-design.md /Users/gx.yao/Desktop/WATI/Github/SRE/wati-config-center/docs/tech-design.md
```

Expected:

- no matches

- [ ] **Step 4: Review the final docs-only diff**

Run:

```bash
git diff -- /Users/gx.yao/Desktop/WATI/Github/SRE/wati-config-center/docs/ui-design.md /Users/gx.yao/Desktop/WATI/Github/SRE/wati-config-center/docs/tech-design.md
```

Expected:

- changes are limited to the new durable UI design doc and a minimal technical-design cross-reference

- [ ] **Step 5: Confirm the worktree is clean after the planned commits**

Run:

```bash
git status --short
```

Expected:

- clean working tree
