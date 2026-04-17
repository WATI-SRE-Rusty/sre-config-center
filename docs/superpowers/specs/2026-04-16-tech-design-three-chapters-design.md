# WATI Config Center Tech Design Three-Chapter Restructure

> Status: Proposed and approved in brainstorming
> Date: 2026-04-16
> Scope: Documentation structure and content only

## 1. Objective

Restructure `docs/tech-design.md` so it becomes easier to use as an implementation-preparation document.

The document should remain a single durable technical design file, but its main body should be reorganized around the three engineering views that matter most before implementation:

- backend API design
- state machine design
- approval and permission matrix

This change is documentation-only. It does not authorize code or API implementation.

## 2. Problem Statement

The current `docs/tech-design.md` contains the right material, but its top-level structure is still organized like a broad technical overview:

- system positioning
- architecture
- domain model
- key flows
- safety
- security
- operations
- appendices

That structure is acceptable for early design, but it is not the most useful shape for implementation preparation. The most actionable design concerns are now:

- what backend interface groups and semantics the control plane needs
- what lifecycle states and transitions the system enforces
- what approval and permission rules gate user actions

Those concerns are present today, but spread across multiple sections. The result is that implementation-facing review still requires too much cross-reading.

## 3. Desired End State

After this change:

- `docs/tech-design.md` remains a single document
- the document begins with a short `Overview`
- the main body of the document is organized into three primary design chapters:
  - `Backend API Design`
  - `State Machine Design`
  - `Approval and Permission Matrix`
- existing valid content is absorbed into those chapters instead of duplicated
- the document remains engineering-design level and does not become a code or endpoint implementation document

## 4. Recommended Structure

## 4.1 Overview

Keep a short front section that establishes shared context before the implementation-oriented chapters begin.

This section should be compressed and should cover only:

- system boundary
- source-of-truth rule
- `service + environment` scope
- `source` and `fragment` as primary domain units
- high-level logical components

This section should not dominate the document. Its purpose is orientation, not full design detail.

## 4.2 Backend API Design

This becomes the first primary chapter.

It should consolidate and replace the current scattered material about:

- read APIs
- change APIs
- reveal APIs
- drift APIs
- version and restore APIs
- source-specific API behavior where needed

The chapter should stay at semantic design level. It should define:

- API groups
- resource scope
- major request intent types
- response and workflow expectations
- how fragment-oriented editing is exposed
- how Cloud Run `envs_secret` differs from normal fragment editing

It should not define:

- concrete HTTP paths
- schema dumps
- handler signatures
- transport-library details

## 4.3 State Machine Design

This becomes the second primary chapter.

It should collect lifecycle logic currently spread across:

- write path
- reveal path
- drift handling
- rollback handling
- conflict handling
- restore semantics
- compensation and finalize behavior

The chapter should define explicit states and transitions for the major control-plane workflows, including:

- `change_request`
- reveal request
- rollback or restore workflow
- drift and reconcile workflow

At minimum it should explain:

- draft
- pending approval
- approved
- executing
- conflicted
- failed
- completed
- finalize-failed or equivalent partial-success state where needed

This chapter should clarify what events move an object from one state to another and which transitions are prohibited.

## 4.4 Approval and Permission Matrix

This becomes the third primary chapter.

It should consolidate material currently spread across RBAC, approval, reveal, and direct-apply sections.

The chapter should define:

- actor categories
- `service + environment` authorization boundary
- direct-apply privilege
- reveal privilege
- rollback privilege
- binding-edit privilege
- secret-rotation privilege

It should include a matrix-style presentation that makes the policy legible at a glance.

The matrix should distinguish at least:

- normal developer
- TL or decision-maker
- approver
- automation actor
- privileged operator if needed

For each role, the matrix should clarify whether the actor can:

- view plain values
- view masked values
- request reveal
- approve reveal
- edit fragment
- submit change request
- direct apply
- rotate linked secret value
- edit Cloud Run secret binding
- execute rollback

## 5. Mapping Rules from the Current Document

The restructure should be additive in clarity, not additive in size. Existing content should be moved, merged, and tightened.

### Move into `Overview`

- technical design goals
- system positioning and boundary
- minimal architecture summary
- compressed domain model preface

### Move into `Backend API Design`

- API logical groups
- read path
- fragment editing semantics
- source-specific interaction rules that affect interface shape
- reveal and rotation interface separation for Cloud Run `envs_secret`

### Move into `State Machine Design`

- write path lifecycle
- conflict handling
- rollback semantics
- restore behavior
- compensation logic
- drift detect and reconcile lifecycle
- reveal flow lifecycle

### Move into `Approval and Permission Matrix`

- authentication and RBAC boundary
- approval integration
- least privilege
- masking and reveal authorization
- TL direct apply behavior

### Keep as supporting subsections, not top-level peers

- storage principles
- operational signals
- drift classes
- backup material

These may remain in supporting sections or appendices if they still add value, but they should no longer drive the top-level document shape.

## 6. Writing Principles

The restructured document should follow these rules:

- keep one document, not a new document tree
- prefer fewer top-level sections with denser internal organization
- reduce repeated explanation across reveal, rollback, and safety topics
- use one canonical place for each rule family
- keep product-facing language out of `docs/tech-design.md`
- keep code-level implementation detail out of `docs/tech-design.md`

## 7. Acceptance Criteria

This restructure is complete when:

- `docs/tech-design.md` still exists as a single durable technical design file
- the front matter is compressed into a short `Overview`
- the document’s primary body is organized into:
  - `Backend API Design`
  - `State Machine Design`
  - `Approval and Permission Matrix`
- fragment editing, reveal, rollback, drift, and Cloud Run `envs_secret` behavior are still covered
- the approval and permission model is legible as a matrix instead of only prose
- duplicated lifecycle explanations are reduced

## 8. Out of Scope

This spec does not authorize:

- code implementation
- endpoint implementation
- database schema implementation
- restoring the old multi-document technical design tree
- splitting `docs/tech-design.md` into separate durable documents

It authorizes only:

- restructuring the content of `docs/tech-design.md`
- tightening and merging existing technical design content
- adding a matrix-style permission section where needed
