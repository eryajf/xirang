# Codebase Structure

## 1) Top-Level Map

| Path | Purpose | Evidence |
|---|---|---|
| `main.go` | Starts the HTTP server and embeds frontend assets | `main.go` |
| `config/` | Environment parsing and startup safety checks | `config/config.go` |
| `controller/` | HTTP handlers, request handling, authorization and response concerns | `controller/system/app.go` |
| `logic/`, `service/` | Reserved business and persistence layer packages | `logic/a_enter.go`, `service/a_enter.go` |
| `model/` | Persisted entities plus request/response DTO packages | `model/system/entities.go` |
| `routes/` | Composition root and route metadata registrations | `routes/a_enter.go`, `routes/system/register.go` |
| `middleware/` | Request ID and CORS middleware | `middleware/request.go` |
| `migration/` | Versioned schema setup and system seed data | `migration/migrations.go` |
| `public/` | Shared database, route metadata, security and HTTP helpers | `public/common/route_meta.go` |
| `ui/` | Vue 3 application and its test/tooling configuration | `ui/package.json` |
| `docs/` | API and secondary-development documentation | `README.md`, `docs/development.md` |
| `tmp/` | Local reference/source material not part of the deliverable | `README.md` |

## 2) Entry Points

- Main runtime entry: `main.go`.
- Application composition: `routes.NewApplication` -> `controller.NewGroup`.
- Secondary entry points: no separate worker or CLI is registered; `Makefile` supplies developer workflows.
- The production image builds the UI before the Go executable and embeds it into the executable.

## 3) Module Boundaries

| Boundary | What belongs here | What must not be here |
|---|---|---|
| `routes/` | Route registration and declarative route metadata | Business rule implementation |
| `controller/system/` | Handler binding, authentication, authorization, audit and transaction orchestration | New unrelated domain modules without a clear boundary |
| `model/` | GORM entities and transport DTOs | HTTP implementation details |
| `migration/` | Schema versions and idempotent seeds | Request-time business logic |
| `ui/src/views/` | Vue pages and page-local modules | Backend authorization decisions |

## 4) Naming and Organization Rules

- Go packages use lower-case directory names; multiword source files are snake_case, for example `api_resources.go` and `authorization_snapshot.go`.
- The backend is organized primarily by technical layer, with the active application code concentrated under `controller/system/`.
- Vue source uses `@` as an alias to `ui/src`; view paths are transformed into component keys by `ui/scripts/generate-component-manifest.ts`.
- UI pages are organized by functional area, for example `ui/src/views/system/operation-log/`.

## 5) Evidence

- `README.md`
- `main.go`
- `routes/a_enter.go`
- `ui/vite.config.ts`
- `ui/scripts/generate-component-manifest.ts`
