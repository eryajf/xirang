---
goal: Lightweight Secure Admin Core Developer Acceleration
version: 1.0
date_created: 2026-08-30
last_updated: 2026-08-31
owner: XiRang
status: Complete
tags: [feature, architecture, security, developer-experience]
---

# Introduction

![Status: Complete](https://img.shields.io/badge/status-Complete-brightgreen)

This plan adds lightweight, compile-time application-extension primitives to XiRang. It preserves the existing single-instance deployment model and its route metadata, permission review, transaction, audit, and component-manifest controls. It deliberately excludes Redis, runtime plugin discovery, tenants, and asynchronous infrastructure.

## 1. Requirements & Constraints

- **REQ-001**: Preserve the existing `/api/v1` API security model, including declarative `RouteMeta`, permission review, audit logging, CSRF protection, and component allowlisting.
- **REQ-002**: Provide a repeatable command that creates a new backend and frontend business-module skeleton from one validated module name.
- **REQ-003**: Make generated modules compile-time explicit; each generated module must expose one route-registration entry and not rely on directory scanning or runtime code loading.
- **REQ-004**: Provide one generic, provider-neutral local file-upload API suitable for future business modules without broadening the branding upload policy.
- **REQ-005**: Provide an authorization data-scope primitive that feature services can apply to department-owned data without changing existing API semantics by default.
- **SEC-001**: Reject unsafe module names and path traversal in the generator and uploaded file names.
- **SEC-002**: Keep file upload permissioned, size limited, MIME-sniffed, and served only through a controlled route.
- **SEC-003**: Do not make route metadata or component keys writable through a runtime plugin mechanism.
- **CON-001**: Do not add Redis, message queues, WebSockets, multi-tenancy, a dynamic plugin loader, or a new database dependency in this version.
- **CON-002**: Keep SQLite and MySQL compatibility and preserve `make build` single-binary delivery.
- **GUD-001**: Reuse `routes/system/register.go`, controller envelopes, transaction/audit middleware, generated component manifest, and GORM migrations.
- **PAT-001**: Use compile-time registration plus generated source templates rather than reflection or directory scanning.

## 2. Implementation Steps

### Implementation Phase 1

- GOAL-001: Add a stable public module contract and a command that generates an explicitly registered feature skeleton.

| Task | Description | Completed | Date |
|------|-------------|-----------|------|
| TASK-001 | Create `public/module/module.go` with `Definition`, `Registrar`, and validation for lower-kebab module identifiers. | ✅ | 2026-08-30 |
| TASK-002 | Create `cmd/xirang/main.go` with `module init <name> [--dry-run]`; render Go layer files, a Vue page, a route-registration file, and a test file below the repository root without overwriting existing files. | ✅ | 2026-08-30 |
| TASK-003 | Add `cmd/xirang/main_test.go` to assert accepted/rejected names, dry-run behavior, generated paths, and existing-file refusal. | ✅ | 2026-08-30 |
| TASK-004 | Add a generated-module integration guide to `docs/development.md`, including the explicit registration and component-manifest commands. | ✅ | 2026-08-30 |

### Implementation Phase 2

- GOAL-002: Add reusable core facilities for data-scoped feature queries and controlled business file uploads.

| Task | Description | Completed | Date |
|------|-------------|-----------|------|
| TASK-005 | Add a `DataScope` field to `Role`, migration version 8, request/response validation, and role administration UI control with explicit scope values `ALL`, `DEPARTMENT_AND_CHILDREN`, `DEPARTMENT`, and `SELF`. | ✅ | 2026-08-31 |
| TASK-006 | Add `public/authz` helpers that calculate the union of a user's role scopes and apply department/owner conditions only when a feature explicitly calls the helper. | ✅ | 2026-08-31 |
| TASK-007 | Add a permissioned local file API with metadata persistence, filename-independent storage, 10 MiB limit, MIME detection, download response headers, and a dedicated `business-file` kind. | ✅ | 2026-08-31 |
| TASK-008 | Add controller and integration tests for data-scope parsing and file upload/download authorization, including size and path-traversal rejection. | ✅ | 2026-08-31 |

### Implementation Phase 3

- GOAL-003: Add the minimum broadly reusable administrative catalog module and document the extension contract.

| Task | Description | Completed | Date |
|------|-------------|-----------|------|
| TASK-009 | Add dictionary type and dictionary value entities, migrations, declarative routes, CRUD controllers, and API-resource seed metadata. | ✅ | 2026-08-31 |
| TASK-010 | Add a Vue dictionary-management page with menu/button permissions, type/value validation, and generated component-manifest validation. | ✅ | 2026-08-31 |
| TASK-011 | Add API and UI tests for dictionary CRUD plus menu/API authorization. | ✅ | 2026-08-31 |

## 3. Alternatives

- **ALT-001**: Copy FastapiAdmin's dynamic filesystem router discovery. Rejected because import-time discovery makes available code and route surface mutable by filesystem contents rather than explicit compilation and review.
- **ALT-002**: Add Redis-backed distributed permission invalidation now. Rejected because the confirmed product scope is single-instance and this introduces an operating dependency without supporting the primary use case.
- **ALT-003**: Build a fully generic runtime CRUD engine. Rejected because database-defined CRUD weakens typed domain validation and expands attack surface; source generation retains type safety and reviewability.

## 4. Dependencies

- **DEP-001**: Existing Gin, GORM, SQLite and MySQL support declared in `go.mod`.
- **DEP-002**: Existing route metadata synchronization in `routes/system/register.go` and component manifest generator in `ui/scripts/generate-component-manifest.ts`.
- **DEP-003**: Node.js 22 and Go 1.24-compatible local toolchains for verification.

## 5. Files

- **FILE-001**: `public/module/module.go` — public compile-time module identifier and definition contract.
- **FILE-002**: `cmd/xirang/main.go` — safe skeleton generator.
- **FILE-003**: `cmd/xirang/main_test.go` — generator unit tests.
- **FILE-004**: `docs/development.md` — generated-module adoption guide.
- **FILE-005**: `model/system/entities.go` and `migration/migrations.go` — later data-scope and file metadata schema changes.
- **FILE-006**: `controller/system/` and `routes/system/register.go` — later APIs and authorization wiring.

## 6. Testing

- **TEST-001**: Run `go test ./cmd/xirang ./public/module` for generator and identifier validation.
- **TEST-002**: Run `go test ./...` after installing a coherent Go toolchain and project-local cache.
- **TEST-003**: Run `pnpm --dir ui routes:manifest`, `pnpm --dir ui routes:check`, and `make ui-check` with Node 22 in an environment that permits `tsx` IPC.
- **TEST-004**: Run the existing MySQL migration suite after schema phases: `XIRANG_TEST_MYSQL_DSN='...' make test-mysql`.

## 7. Risks & Assumptions

- **RISK-001**: A skeleton generator can drift from repository conventions; template output will be checked by generator tests and documented as a source-owned starter rather than a runtime module loader.
- **RISK-002**: Data scopes require each business query to opt in; automatic global filters would be unsafe because ownership semantics differ by entity.
- **RISK-003**: Local files are appropriate for the confirmed lightweight single-instance target but must later receive a storage adapter before shared deployment.
- **ASSUMPTION-001**: The user wants the first delivery to prioritize compile-time developer acceleration and security primitives over a large runtime CRUD engine.
- **ASSUMPTION-002**: All phases in this plan are implemented for the confirmed single-instance local-storage scope.

## 8. Related Specifications / Further Reading

[Lightweight-core assessment](../docs/codebase/CONCERNS.md)
[Current secondary-development guide](../docs/development.md)
[FastapiAdmin reference](../tmp/FastapiAdmin/README.md)
