# External Integrations

## 1) Integration Inventory

| System | Type | Purpose | Auth model | Criticality | Evidence |
|---|---|---|---|---|---|
| SQLite | Embedded relational database | Default application persistence | Filesystem access | High | `go.mod`, `.env.example` |
| MySQL | Relational database | Optional production persistence | DSN from environment | High | `go.mod`, `.env.example` |
| Browser UI | Embedded static application | Administrative interface | Bearer access token plus HttpOnly refresh cookie | High | `main.go`, `controller/system/auth.go` |
| Local branding files | Filesystem storage | Logo and favicon uploads | Authenticated API and local writable directory | Medium | `.env.example`, `docs/development.md` |

No outbound SaaS API, queue, cache, object storage, or message bus integration was identified in the application source.

## 2) Data Stores

| Store | Role | Access layer | Key risk | Evidence |
|---|---|---|---|---|
| SQLite file | Development/default data | `public/common.OpenDatabase`, GORM | Unsuitable for horizontally scaled writes | `public/common/database.go`, `.env.example` |
| MySQL | Alternative persistent data | Same GORM access layer | Migration compatibility must remain tested | `public/common/database.go`, `controller/system/mysql_integration_test.go` |
| Upload directory | Branding assets only | Settings controller | Local storage does not provide shared, signed or lifecycle-managed objects | `.env.example`, `docs/development.md` |

## 3) Secrets and Credentials Handling

- Credential sources: environment variables only for database connection, JWT material, startup admin password and cookie policy.
- Production startup rejects insecure JWT and admin-password defaults.
- Refresh tokens are not persisted in plaintext; `RefreshSession.TokenHash` is stored instead.
- Third-party credential lifecycle is not applicable because no third-party provider is configured.

## 4) Reliability and Failure Behavior

- HTTP server timeouts and graceful shutdown are configured in `main.go`.
- `/healthz` separates liveness from `/readyz` database reachability.
- No retry, backoff, circuit breaker, object-storage fallback or external-service timeout policy was found.

## 5) Observability for Integrations

- Database readiness is observable through `/readyz`.
- Operation records capture request outcome and duration in the primary database.
- Prometheus metrics, distributed traces, JSON structured logs and external dependency dashboards were not found.

## 6) Evidence

- `.env.example`
- `main.go`
- `controller/system/health.go`
- `controller/system/security.go`
- `model/auth/refresh_session.go`
