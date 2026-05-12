# Config Center Backend Module 12 Observability Hardening And Release Readiness Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add operational health endpoints, lightweight metrics, sensitive-value redaction checks, and CI commands for backend release readiness.

**Status:** Completed and merged to `main`.

**Feature commit:** `cbb9779 feat: add observability hardening release readiness`

**Merged commit:** `e75d378 merge: config center backend module 12`

**Architecture:** Keep health and metrics handlers thin and dependency-light. Add a small observability package for redaction and in-process counters, expose health endpoints through the go-zero API contract, and add GitHub Actions CI for Node doc/prototype tests and Go backend tests. Avoid logging or metric labels that can contain secret plaintext.

**Tech Stack:** Go 1.24, go-zero 1.10.1, PostgreSQL pgxpool ping checks, Go `testing`, Node test runner, GitHub Actions.

---

## Source Documents

- `docs/superpowers/plans/2026-04-29-config-center-backend-module-roadmap.md`
- `apps/api/api/configcenter.api`
- `apps/api/internal/svc/servicecontext.go`
- `package.json`

## Current Baseline

- Module 11 is merged to local `main` at merge commit `c03da68`.
- No health or metrics endpoints exist.
- Audit write paths already store redacted metadata, but there is no central redaction helper or regression test.
- `package.json` already has `test` and `test:api` commands.
- No `.github/workflows` CI config exists.

## Non-Goals

- Do not add production React code.
- Do not add external metrics libraries or tracing exporters.
- Do not push.

## File Structure

- Modify `apps/api/api/configcenter.api`: add health and metrics response types/routes.
- Regenerate go-zero routes/types and add health handler/logic files.
- Add `apps/api/internal/observability/redact.go` and tests.
- Add `apps/api/internal/observability/metrics.go` and tests.
- Update service context with DB ping readiness helper.
- Add `.github/workflows/config-center-backend.yml`.
- Update roadmap and this module plan after merge.

## Task 1: Redaction And Metrics Helpers

- [x] Add `observability.RedactValue`, `RedactMap`, and `ContainsSensitivePlaintext`.
- [x] Add in-memory metrics snapshot for process uptime and request counters.
- [x] Test secret-looking keys and values are redacted.
- [x] Verify `cd apps/api && go test ./internal/observability -count=1`.

## Task 2: Health And Metrics API

- [x] Add `/api/v1/health/live`, `/api/v1/health/ready`, and `/api/v1/metrics` routes.
- [x] Implement live health without dependencies.
- [x] Implement ready health with database ping when DB is configured; skip DB ping when no DB pool exists.
- [x] Implement metrics response with uptime and source/request counters.
- [x] Verify `cd apps/api && go test ./internal/handler/health ./internal/logic/health -count=1`.

## Task 3: Audit And Logging Hardening Tests

- [x] Add tests proving secret-view audit metadata does not include plaintext or token values.
- [x] Add tests proving request/source-version metadata hashes do not include plaintext values.
- [x] Verify `cd apps/api && go test ./internal/logic/secretviews ./internal/logic/requests -count=1`.

## Task 4: CI Workflow

- [x] Add `.github/workflows/config-center-backend.yml`.
- [x] Run npm tests at repo root.
- [x] Run Go tests in `apps/api`.
- [x] Use Go 1.24.x and Node 22.x.

## Task 5: Full Verification And Merge

- [x] Run `cd apps/api && go test ./...`.
- [x] Run `npm test`.
- [x] Commit Module 12 on `codex/config-center-backend-module-12`.
- [x] Merge locally to `main`.
- [x] Update Module 12 plan and roadmap status after merge.

## Self-Review

- Health endpoints cover process and database readiness.
- Sensitive values are centrally redacted and tested.
- CI runs both Node doc/prototype tests and Go backend tests.
