# Config Center Backend Module 11 Source Adapters Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Implement production-shaped source adapters for Helm values, Cloud Run env vars, Cloud Run secret env bindings, Secret Manager secret values, Kubernetes Secrets, and NFS files.

**Status:** Completed and merged to `main`.

**Feature commit:** `de5045d feat: implement source adapters`

**Merged commit:** `c03da68 merge: config center backend module 11`

**Architecture:** Keep the existing `adapter.Connector` contract and add source-type connectors behind small client interfaces. Use deterministic parser/renderer logic and fake client implementations in tests so no Helm, Cloud Run, Secret Manager, Kubernetes, or NFS external system is contacted during CI. Register adapters through service context only when explicitly configured; otherwise tests and local scaffold keep using injected registries.

**Tech Stack:** Go 1.24, standard-library JSON/YAML-compatible parsing where practical, adapter client interfaces, Go `testing`.

---

## Source Documents

- `docs/superpowers/plans/2026-04-29-config-center-backend-module-roadmap.md`
- `docs/superpowers/specs/2026-04-29-config-center-backend-implementation-spec-design.md`
- `docs/tech-design.md`
- `apps/api/internal/adapter/contract.go`

## Current Baseline

- Module 10 is merged to local `main` at merge commit `4bbf978`.
- `adapter.Connector` supports read, secret resolution, validate, backup, and apply.
- Request execution already uses adapter read/validate/backup/apply and persists source versions.
- Secret-view consume already uses adapter secret resolution.
- Only `MemoryConnector` exists.

## Non-Goals

- Do not call live GCP, Kubernetes, Helm, or NFS services in tests.
- Do not store secret plaintext in normal reads, source versions, snapshots, logs, audit metadata, or request metadata.
- Do not add frontend code.
- Do not push.

## File Structure

- Add `apps/api/internal/adapter/native.go`: source-type registry constructor.
- Add `apps/api/internal/adapter/common.go`: helpers for selectors, JSON object parsing, masking, revision hashing, and snapshots.
- Add `apps/api/internal/adapter/helm_values.go` and tests.
- Add `apps/api/internal/adapter/cloud_run.go` and tests for `cloud_run_envs` and `cloud_run_envs_secret`.
- Add `apps/api/internal/adapter/secret_manager.go` and tests.
- Add `apps/api/internal/adapter/kubernetes_secret.go` and tests.
- Add `apps/api/internal/adapter/nfs_file.go` and tests.
- Update `apps/api/internal/svc/servicecontext.go` to register native adapters only when adapter config enables them.
- Update `apps/api/internal/config/config.go` and `apps/api/etc/configcenter.yaml` with optional adapter config.

## Adapter Semantics

- Helm values:
  - `native_ref.path` points to a values file.
  - `selector.path` is a dot path under the YAML/JSON document.
  - normal read masks values when fragment sensitivity is secret-like.
  - apply updates only the selected path.
- Cloud Run envs:
  - client interface reads and writes env var maps.
  - `selector.keys` limits editable keys.
  - native revision uses service revision/etag.
- Cloud Run envs secret:
  - client interface reads and writes env-to-secret binding maps.
  - normal read shows secret references only, never plaintext.
  - secret resolution reads through the secret client.
- Secret Manager secret value:
  - normal read returns masked placeholder and native revision.
  - secret resolution returns plaintext only through `ResolveSecret`.
  - apply writes a new secret version through the client interface.
- Kubernetes Secret:
  - normal read returns masked key/value placeholders.
  - secret resolution decodes the selected key only.
  - apply updates selected key values and preserves unrelated keys.
- NFS file:
  - normal read returns file content or masked content based on selector sensitivity.
  - native revision is `nfs:{sha256(content)}:{mtime}`.
  - apply writes only the selected file path after path validation.

## Task 1: Shared Adapter Helpers And Registry

- [x] Add shared helper functions for required string fields, selector string lists, masking, SHA-256 revision hashes, and JSON object rendering.
- [x] Add `NewNativeRegistry(config NativeConfig) *Registry`.
- [x] Add optional config wiring without enabling live adapters by default.
- [x] Verify `cd apps/api && go test ./internal/adapter -run TestNativeRegistry -count=1`.

## Task 2: Helm Values Adapter

- [x] Implement read/validate/backup/apply for file-backed Helm values.
- [x] Test selected path read, selected path apply, revision conflict validation, and backup metadata.
- [x] Verify `cd apps/api && go test ./internal/adapter -run Helm -count=1`.

## Task 3: Cloud Run Adapters

- [x] Implement `CloudRunClient` interface and `cloud_run_envs` adapter.
- [x] Implement `cloud_run_envs_secret` adapter using secret reference bindings.
- [x] Test env reads, secret binding masking, apply, and conflict validation.
- [x] Verify `cd apps/api && go test ./internal/adapter -run CloudRun -count=1`.

## Task 4: Secret Manager And Kubernetes Secret Adapters

- [x] Implement `SecretManagerClient` interface and `secret_manager_secret` adapter.
- [x] Implement `KubernetesSecretClient` interface and `kubernetes_secret` adapter.
- [x] Test normal read masking, `ResolveSecret`, apply, and revision validation.
- [x] Verify `cd apps/api && go test ./internal/adapter -run 'SecretManager|Kubernetes' -count=1`.

## Task 5: NFS File Adapter

- [x] Implement path-safe NFS file read/backup/apply using `native_ref.root` and `native_ref.path`.
- [x] Test revision format, path traversal rejection, backup metadata, and apply.
- [x] Verify `cd apps/api && go test ./internal/adapter -run NFS -count=1`.

## Task 6: Full Verification And Merge

- [x] Run `cd apps/api && go test ./...`.
- [x] Run `npm test`.
- [x] Commit Module 11 on `codex/config-center-backend-module-11`.
- [x] Merge locally to `main`.
- [x] Update Module 11 plan and roadmap status after merge.

## Self-Review

- Each source type has adapter tests and shares the same contract.
- Tests use fake/local clients only and never require external credentials.
- Normal reads stay masked for secret-bearing adapters; plaintext appears only through `ResolveSecret`.
