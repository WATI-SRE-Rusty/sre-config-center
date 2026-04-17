# Config Center CRUD Interactions Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Fold the approved CRUD interaction design into the durable product and technical documents so the repo reflects the current control-plane model for configuration viewing, editing, masking, backup, rollback, and Cloud Run `envs_secret` behavior.

**Architecture:** Keep `docs/prd.md` product-focused and update `docs/tech-design.md` with the operational and interaction rules from the new spec. Do not create new durable design trees; only enrich the existing two-document model and keep spec and plan artifacts under `docs/superpowers/`.

**Tech Stack:** Markdown documentation, Git

---

### Task 1: Verify documentation baseline and target write set

**Files:**
- Modify: `/Users/gx.yao/Desktop/WATI/Github/SRE/wati-config-center/docs/prd.md`
- Modify: `/Users/gx.yao/Desktop/WATI/Github/SRE/wati-config-center/docs/tech-design.md`
- Reference: `/Users/gx.yao/Desktop/WATI/Github/SRE/wati-config-center/docs/superpowers/specs/2026-04-16-config-center-crud-interactions-design.md`

- [ ] **Step 1: Inspect current docs and confirm only the two durable docs need updates**

Run:

```bash
find /Users/gx.yao/Desktop/WATI/Github/SRE/wati-config-center/docs -maxdepth 3 -type f | sort
```

Expected:

- includes `/Users/gx.yao/Desktop/WATI/Github/SRE/wati-config-center/docs/prd.md`
- includes `/Users/gx.yao/Desktop/WATI/Github/SRE/wati-config-center/docs/tech-design.md`
- includes the new spec under `/Users/gx.yao/Desktop/WATI/Github/SRE/wati-config-center/docs/superpowers/specs/`

- [ ] **Step 2: Re-read the approved CRUD interaction spec and note what belongs in PRD versus technical design**

Run:

```bash
sed -n '1,260p' /Users/gx.yao/Desktop/WATI/Github/SRE/wati-config-center/docs/superpowers/specs/2026-04-16-config-center-crud-interactions-design.md
```

Expected:

- confirms product-level principles for viewing, controlled updates, backup, rollback, and reveal governance
- confirms technical-level rules for fragments, masking, conflict handling, and Cloud Run `envs_secret`

- [ ] **Step 3: Inspect the current two durable docs before editing**

Run:

```bash
sed -n '1,220p' /Users/gx.yao/Desktop/WATI/Github/SRE/wati-config-center/docs/prd.md
sed -n '1,320p' /Users/gx.yao/Desktop/WATI/Github/SRE/wati-config-center/docs/tech-design.md
```

Expected:

- `prd.md` stays product-first
- `tech-design.md` is the only durable engineering design target

- [ ] **Step 4: Commit the unchanged baseline if the worktree is not clean**

Run:

```bash
git status --short
```

Expected:

- either clean output or only the current spec/plan artifacts pending

### Task 2: Update `docs/prd.md` with the refined product interaction model

**Files:**
- Modify: `/Users/gx.yao/Desktop/WATI/Github/SRE/wati-config-center/docs/prd.md`

- [ ] **Step 1: Update the PRD product language so it reflects fragment-based control without absorbing engineering detail**

Apply these content changes to `docs/prd.md`:

```md
## 2. Product Goals

- Provide a unified view of managed configuration across services and environments
- Make configuration changes controlled, auditable, and recoverable
- Let users manage only imported, already-existing configuration sources
- Show service-relevant configuration fragments instead of forcing users to inspect full native resources
- Track version history for managed sources
- Detect and handle drift between declared and runtime state
- Support safe rollback through a controlled restore workflow
- Centralize sensitive access controls, approval, and auditability
```

```md
## 5. Core Capabilities

### Unified Configuration View

Users can inspect managed configuration by `service + environment` through one product surface instead of manually traversing multiple systems. The product may provide key search and quick navigation, but the managed viewing unit remains the source fragment relevant to that service and environment.

### Configuration Change Workflow

All supported changes are submitted through a controlled workflow rather than direct unmanaged edits through the product. Users edit the whole managed fragment for a source, not item-level patches across heterogeneous formats.

### Secret Management Workflow

Sensitive values are handled with stricter access control, approval, and audit requirements than non-sensitive configuration. Secret references and real secret payloads may use different interaction paths when the source system separates bindings from stored values.

### Version History and Rollback

Managed sources maintain usable version history, and rollback is supported as a controlled restore action based on full native-resource backup.
```

```md
## 6. Key Workflows

### View Configuration

The user selects a service and environment and receives a unified view of managed fragments, with sensitivity-aware rendering and source-native drill-down.

### Update Configuration

The user edits a managed fragment in its native text format, reviews a redacted native diff, and submits the change through approval or direct-apply governance.

### Reveal Secret

The user initiates a dedicated secret reveal flow rather than relying on normal read APIs. For secret-reference sources, reveal applies to the linked secret rather than the binding text itself.

### Initiate Rollback

The user selects a prior backup snapshot and initiates a controlled restore workflow that restores the full native resource and creates a new execution record.
```

- [ ] **Step 2: Verify the PRD still avoids low-level engineering terms**

Run:

```bash
rg -n 'managed fragment|expected revision|conflicted|regex|envs_secret|Secret Manager version|three-way merge' /Users/gx.yao/Desktop/WATI/Github/SRE/wati-config-center/docs/prd.md
```

Expected:

- no matches for engineering-specific mechanics

- [ ] **Step 3: Re-read the updated PRD for tone and scope**

Run:

```bash
sed -n '1,220p' /Users/gx.yao/Desktop/WATI/Github/SRE/wati-config-center/docs/prd.md
```

Expected:

- product-first wording
- no code-level or storage-level mechanics

- [ ] **Step 4: Commit the PRD refinement**

Run:

```bash
git add /Users/gx.yao/Desktop/WATI/Github/SRE/wati-config-center/docs/prd.md
git commit -m "docs: refine prd for config center crud interactions"
```

Expected:

- one commit containing only the PRD refinement

### Task 3: Expand `docs/tech-design.md` with the approved CRUD control-plane design

**Files:**
- Modify: `/Users/gx.yao/Desktop/WATI/Github/SRE/wati-config-center/docs/tech-design.md`

- [ ] **Step 1: Add real source context and fragment-based control boundaries**

Update `docs/tech-design.md` so it explicitly covers:

```md
## 2. System Positioning and Boundary

Config Center is a configuration control plane for imported existing sources. It manages configuration at `service + env` scope and supports real environment names such as `mt-dev-inbox`, `st-stage`, `mt-prod`, and `eu-prod`.

It coordinates four major source patterns in the current estate:

- Filestore-backed configuration files mounted into GKE workloads
- Helm values files that expose service-relevant `configmap` fragments
- Kubernetes Secret resources referenced by GKE workloads
- Cloud Run configuration JSON files containing `envs` and `envs_secret`, where `envs_secret` binds environment variables to Secret Manager secrets
```

```md
## 4. Configuration Domain Model

### 4.3 `source`

A native configuration resource imported into Config Center, such as a Helm values file, Cloud Run config file, Kubernetes Secret resource, Filestore file, or Secret Manager secret.

### 4.4 `fragment`

The exact editable portion of a native source exposed to the product. Examples include `configmap[common].data` inside a Helm values file, `envs` inside a Cloud Run config JSON file, or a managed Filestore file body.
```

- [ ] **Step 2: Replace item-patch framing with fragment-native editing**

Update the flow and design sections so they say:

```md
## 5.2 Write Path

1. Client selects a managed fragment within `service + env`
2. Control plane loads the current native fragment
3. The fragment is rendered in native text format with sensitivity-aware masking
4. The user edits the whole fragment
5. Syntax validation and revision checks run
6. A redacted native diff is reviewed
7. The control plane captures a full native-resource backup
8. Connectors apply the write to the source
9. Execution, backup reference, and audit state are recorded
```

```md
## 6. Change Safety Design

Changes are serialized by `service + env`. The system does not perform item-level merge logic or automatic three-way merges. If a native source changes between draft preparation and apply, the change becomes conflicted and must be re-reviewed against the latest native state.
```

- [ ] **Step 3: Add masking rules and NFS sensitivity handling**

Add a security subsection containing:

```md
## 7.3 Secret Reveal and Masking Protocol

The product uses a two-class rendering model:

- `plain`
- `masked`

Masked values are hidden by default. TL or other authorized viewers may reveal them directly. Normal developers must submit a reveal request.

When a masked field is not visible to the current actor, the editor renders a stable placeholder. If the placeholder is unchanged at submit time, the underlying secret value is preserved. If it is replaced by new text, the change is treated as a sensitive update.

For NFS-backed files and other YAML or JSON fragments, masked fields are detected through configurable regex-based rules on field names, key paths, and naming patterns such as `*_TOKEN`, `*_PASSWORD`, `*_SECRET`, and `*_API_KEY`.
```

- [ ] **Step 4: Add source-specific interaction rules, especially Cloud Run `envs_secret`**

Add an operations or appendix section with this content:

```md
## 9. Appendix: Source-Specific Interaction Rules

### Helm values

The source is the full values file. The editable unit is a managed fragment such as `configmap[api].data`, `configmap[common].data`, or `configmap[whatsapp_inbox].data`. Users never edit the entire values file through Config Center.

### Kubernetes Secret

The source is the native secret resource. The editable unit is the full secret payload rendered in a native YAML-oriented form.

### Cloud Run `envs`

The source is the service environment JSON file. The editable unit is the `envs` fragment inside that file.

### Cloud Run `envs_secret`

This is a composite interaction model:

- the repo fragment stores the binding from env var name to `secret_key_ref`
- the linked Secret Manager secret stores the actual value

Binding edits modify only the repo fragment. Reveal and rotation apply to the linked Secret Manager secret through a dedicated flow. Rollback must distinguish binding rollback from linked secret-value rollback.

### Filestore / NFS

The source is the mounted configuration file or registered file fragment. The editable unit is the registered native file content with masking rules applied before rendering.
```

- [ ] **Step 5: Re-read the updated technical design and verify the new sections fit the existing structure**

Run:

```bash
sed -n '1,360p' /Users/gx.yao/Desktop/WATI/Github/SRE/wati-config-center/docs/tech-design.md
```

Expected:

- fragment-based editing is explicit
- masking rules are explicit
- Cloud Run `envs_secret` special handling is explicit

- [ ] **Step 6: Commit the technical design expansion**

Run:

```bash
git add /Users/gx.yao/Desktop/WATI/Github/SRE/wati-config-center/docs/tech-design.md
git commit -m "docs: expand technical design for config center crud flows"
```

Expected:

- one commit containing only the technical design update

### Task 4: Validate the final two-document model and integration consistency

**Files:**
- Verify: `/Users/gx.yao/Desktop/WATI/Github/SRE/wati-config-center/docs/prd.md`
- Verify: `/Users/gx.yao/Desktop/WATI/Github/SRE/wati-config-center/docs/tech-design.md`

- [ ] **Step 1: Confirm the durable docs now reflect the approved CRUD interaction design**

Run:

```bash
rg -n 'fragment|masked|Cloud Run `envs_secret`|Secret Manager|rollback|backup' /Users/gx.yao/Desktop/WATI/Github/SRE/wati-config-center/docs/tech-design.md
```

Expected:

- matches for fragment-based editing, masking, Cloud Run `envs_secret`, rollback, and backup semantics

- [ ] **Step 2: Confirm the PRD and technical design boundaries remain clean**

Run:

```bash
rg -n 'three-way merge|regex-based|revision check|conflicted|composite interaction model' /Users/gx.yao/Desktop/WATI/Github/SRE/wati-config-center/docs/prd.md
```

Expected:

- no matches

- [ ] **Step 3: Run a placeholder and drift scan across the two durable docs**

Run:

```bash
rg -n 'TODO|TBD|xxx' /Users/gx.yao/Desktop/WATI/Github/SRE/wati-config-center/docs/prd.md /Users/gx.yao/Desktop/WATI/Github/SRE/wati-config-center/docs/tech-design.md
```

Expected:

- no matches

- [ ] **Step 4: Review the final docs-only diff**

Run:

```bash
git diff -- /Users/gx.yao/Desktop/WATI/Github/SRE/wati-config-center/docs/prd.md /Users/gx.yao/Desktop/WATI/Github/SRE/wati-config-center/docs/tech-design.md
```

Expected:

- changes are limited to documentation
- no accidental file additions outside the intended docs

- [ ] **Step 5: Commit the final validation state**

Run:

```bash
git status --short
```

Expected:

- clean working tree after the two documentation commits above
