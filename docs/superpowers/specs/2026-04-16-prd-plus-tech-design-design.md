# WATI Config Center PRD Plus Technical Design

> Status: Proposed and approved in brainstorming
> Date: 2026-04-16
> Scope: Documentation structure and content only

## 1. Objective

Add a single technical design document for developers and SREs without undoing the recent simplification to a PRD-centered documentation model.

The target end state is:

- keep `docs/prd.md` as the product-facing entry document
- add `docs/tech-design.md` as the engineering-facing technical design
- do not restore the previous multi-document design tree

This change is documentation-only. It does not authorize code changes or implementation work.

## 2. Problem Statement

The current [docs/prd.md](/Users/gx.yao/Desktop/WATI/Github/SRE/wati-config-center/docs/prd.md) is appropriate as a product requirements document, but it now carries only high-level constraints.

That creates a gap for the intended engineering audience:

- developers need a stable description of system boundaries and design rules
- SREs need a stable description of change safety, rollback, drift handling, and secret access constraints

Without a dedicated technical design document, critical configuration-control concepts are either missing or compressed into product-level language that is too shallow for engineering review.

## 3. Desired End State

After this change:

- `docs/prd.md` remains the product requirements document
- `docs/tech-design.md` exists as a single engineering design document
- `docs/` contains exactly these two durable documents

No additional design subtree should be restored.

## 4. Documentation Model

The documentation model becomes intentionally two-layered:

### 4.1 PRD

`docs/prd.md` answers:

- what product problem exists
- who the users are
- what the product must do
- what it explicitly will not do
- what product-level rules shape behavior

### 4.2 Technical Design

`docs/tech-design.md` answers:

- how the system is structured
- what core technical objects exist
- how change safety works
- how sensitive access is controlled
- how drift and rollback are modeled
- what interface and storage boundaries exist

The PRD remains product-first. The technical design remains engineering-first.

## 5. Recommended Structure for `docs/tech-design.md`

## 5.1 Technical Design Goals

State that the document serves developers and SREs and exists to define architecture, control-plane rules, operational safety, and storage or interface boundaries.

## 5.2 System Positioning and Boundary

Define Config Center as a configuration control plane:

- not a replacement for source systems
- not a deployment system
- not a code-level implementation document

## 5.3 System Architecture

Cover the major components and their responsibilities:

- API and UI surface
- Registry
- Connector layer
- Change orchestrator
- Version and drift control
- Security and audit
- Backup and restore support

## 5.4 Configuration Domain Model

Define the core engineering objects:

- `service`
- `environment`
- `source`
- `item`
- `change_request`
- `source_version`
- `drift_record`
- `restore_job`

## 5.5 Key Flows

Describe the key technical flows:

- read path
- write path
- secret reveal path
- drift detection and reconcile path
- rollback path

## 5.6 Change Safety Design

This should be the most important chapter in the document.

Include:

- concurrency boundary
- idempotency
- expected revision checking
- conflict handling
- compensation concepts
- rollback as a new change rather than history mutation

## 5.7 Security and Compliance Design

Include:

- authentication and RBAC boundary
- approval integration
- secret reveal protocol
- audit, log, trace, and metric redaction
- least-privilege expectations

## 5.8 Operations and Recovery Design

Include:

- backup material
- restore semantics
- drift classes
- repair planning
- operational signals and control expectations

## 5.9 Appendix: API Logical Groups

Describe API families at a grouping level only:

- read APIs
- change APIs
- reveal APIs
- drift APIs
- version and restore APIs

Do not turn this into a full endpoint catalog.

## 5.10 Appendix: Data and Storage Model

Describe:

- what must be persisted
- why it must be persisted
- consistency constraints
- version-chain and audit-storage principles

Do not include code, migrations, or full SQL schema dumps.

## 5.11 Non-Goals and Implementation Leave-Behind

Make explicit that this document does not cover:

- code structure
- package layout
- migration syntax
- handler signatures
- detailed implementation tasks

## 6. Content Boundary Between PRD and Technical Design

The split must be explicit to prevent duplicate or drifting content.

### Keep in `docs/prd.md`

- product background
- goals and non-goals
- users and use cases
- product capabilities
- business workflow descriptions
- success criteria
- scope boundary and future evolution

### Move or elaborate in `docs/tech-design.md`

- `change_request` as the only write entry point
- `service + environment` serialization
- rollback semantics
- source-system authority boundary
- secret reveal protocol details
- drift and reconcile definitions
- version-chain model
- backup, audit, and least-privilege rules
- API grouping and storage principles

### Keep in PRD only as product-level principle

The PRD may still contain short principle statements such as:

- changes are controlled
- sensitive access is governed
- rollback is supported

But the technical mechanism belongs in the technical design document.

## 7. Migration Rules

This change should not recreate the previous multi-document library.

Required migration rules:

1. Keep `docs/prd.md` and lightly trim it if needed to remain product-first.
2. Add one new file: `docs/tech-design.md`.
3. Do not recreate `docs/design/`.
4. Do not introduce code-level implementation details.
5. Avoid duplicating full sections between PRD and technical design.

## 8. Acceptance Criteria

This redesign is complete when:

- `docs/prd.md` remains as the product document
- `docs/tech-design.md` exists and is sufficient for development and SRE review
- the technical design covers architecture, state model, change safety, security, operations, API grouping, and storage principles
- the PRD remains product-first rather than absorbing detailed engineering mechanics
- no multi-document design tree is reintroduced

## 9. Out of Scope

This spec does not authorize:

- code implementation changes
- API implementation changes
- database migrations
- restoration of the previous design-doc tree

It authorizes only:

- updating `docs/prd.md` if needed for clearer boundary
- creating `docs/tech-design.md`
- adjusting documentation content to maintain a clean PRD/technical-design split
