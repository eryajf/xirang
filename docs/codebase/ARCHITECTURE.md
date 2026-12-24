# Architecture

## 1) Architectural Style

- Primary style: layered Go application with a server-driven Vue admin UI.
- Why: routes declare metadata, controllers compose HTTP/security/persistence behavior, and models/migrations define data shape and lifecycle.
- Primary constraints: frontend components must be manifest-listed; permissioned APIs must be discovered and approved; mutations must produce an audit record before commit.

## 2) System Flow

```text
main.go -> routes.NewApplication -> controller group / Gin middleware
-> registered RouteMeta -> authentication and authorization
-> controller handler / GORM transaction -> SQLite or MySQL
-> buffered response + operation log -> Vue UI
```

1. `main.go` creates the application and configures bounded HTTP server timeouts.
2. `routes/system/register.go` declares method, path, code, group and access type for every API.
3. `controller/system/app.go` maps this metadata to Gin handlers; authentication and access type checks run before handlers.
4. Permissioned requests use an in-process authorization snapshot built from role/API joins in `authorization_snapshot.go`.
5. `transactionAndAudit` wraps mutations, records the operation log, commits, and publishes a refreshed snapshot after a successful authorization change.
6. The browser receives menus/routes from the backend and only dynamically loads manifest-approved Vue components.

## 3) Layer/Module Responsibilities

| Layer or module | Owns | Must not own | Evidence |
|---|---|---|---|
| `routes` | Stable route metadata contract | Manually editable runtime API inventory | `routes/system/register.go` |
| `controller/system` | HTTP flow, security, audit, system management | Reusable vertical business module boundaries | `controller/system/app.go`, `controller/system/transaction.go` |
| `migration` | Schema evolution and bootstrap records | Cross-instance coordination | `migration/migrations.go` |
| `ui/router/core` | Dynamic menu validation and component loading | Backend authorization | `ui/src/router/core/ComponentLoader.ts` |
| `public/common` | Shared database and route abstractions | Feature-specific policy | `public/common/route_meta.go` |

## 4) Reused Patterns

| Pattern | Where found | Why it exists |
|---|---|---|
| Declarative route registry | `routes/auth/register.go`, `routes/system/register.go` | Makes runtime API discovery and approval possible |
| Immutable authorization snapshot | `controller/system/authorization_snapshot.go` | Avoids role/API join queries on each permission check |
| Unit-of-work plus audit boundary | `controller/system/transaction.go` | Commits successful mutations and their audit record together |
| Component manifest allowlist | `ui/scripts/generate-component-manifest.ts`, `controller/system/component_manifest.go` | Prevents database menu records from loading arbitrary frontend modules |
| Refresh-session family rotation | `controller/system/auth.go`, `model/auth/refresh_session.go` | Detects refresh-token reuse and revokes a compromised session family |

## 5) Known Architectural Risks

- Authorization snapshots are explicitly process-local; a role or permission change does not propagate to other application instances.
- `transactionAndAudit` holds one application-wide authorization lock for every mutation, so unrelated writes are serialized.
- Most active business behavior currently lives in `controller/system/`; the placeholder `logic/` and `service/` packages do not yet provide a reusable feature-module pattern.

## 6) Evidence

- `main.go`
- `routes/system/register.go`
- `controller/system/app.go`
- `controller/system/authorization_snapshot.go`
- `controller/system/transaction.go`
