# Codebase Concerns

## 1) Top Risks (Prioritized)

| Severity | Concern | Evidence | Impact | Suggested action |
|---|---|---|---|---|
| High for multi-instance deployments | Authorization state is process-local and the development guide states cross-instance broadcasting is absent | `controller/system/authorization_snapshot.go`, `docs/development.md` | Permission changes can take effect differently on different replicas | Move invalidation/version state to Redis or a durable event channel before horizontal scaling |
| High | Every mutation takes the application-wide authorization write lock while request processing and audit commit run | `controller/system/transaction.go` | Unrelated writes serialize, increasing latency and throttling throughput | Scope locking to snapshot publication; use immutable/versioned snapshots or an event-driven invalidation path |
| High | Production operations lack metrics, tracing, structured logs, backups and restore verification | `controller/system/health.go`, `main.go`, `.github/workflows/ci.yml` | Incidents and data recovery cannot be managed confidently | Add OpenTelemetry/Prometheus, JSON logging, backup/restore runbook and scheduled restore test |
| Medium | Test gate is unable to run locally due to inconsistent host runtimes | `Makefile`; local command results recorded in `TESTING.md` | Regressions may go unverified outside CI | Pin toolchains (for example mise/asdf or containerized checks) and use a project-local Go cache |
| Medium | Framework-level business modules and generator extension points are not present | `routes/system/register.go`, `logic/`, `service/` | Each new domain will repeat CRUD, permissions, pages and migration wiring | Introduce explicit module contracts and a schema-first CRUD/scaffolding path |

## 2) Technical Debt

| Debt item | Why it exists | Where | Risk if ignored | Suggested fix |
|---|---|---|---|---|
| Controller concentration | Template rebuild places active system behavior in one package | `controller/system/` | New modules become coupled to platform internals | Establish a feature-module template: model, request DTO, service, route metadata, migration, Vue page, tests |
| Manual migration chain | Versions are hand-written with historical marker migrations | `migration/migrations.go` | Schema upgrades grow harder to review, test and roll back | Require numbered forward migrations, migration tests and a documented backup/rollback policy |
| Branding-only storage | Existing upload flow is intentionally limited to logo/favicon | `docs/development.md`, `SystemAsset` | Business modules will invent incompatible file handling | Add a provider-neutral file service with local/S3-compatible adapters, quotas and lifecycle rules |
| No API contract artifact | API conventions are prose and route metadata | `docs/api.md`, `routes/system/register.go` | Client generation and external integration validation are manual | Generate OpenAPI from the route/DTO contract and validate breaking changes in CI |

## 3) Security Concerns

| Risk | OWASP category | Evidence | Current mitigation | Gap |
|---|---|---|---|---|
| Credential stuffing and brute-force login | A07 | `routes/auth/register.go`, `controller/system/auth.go` | Argon2id passwords, short access tokens, refresh rotation | No login rate limit, progressive delay, CAPTCHA policy or alerting found |
| Account takeover of privileged users | A07 | `routes/auth/register.go` | Logout-all and authorization-version invalidation | No TOTP/WebAuthn MFA, device/session list, login history or per-session revocation UI/API found |
| Over-broad data access | A01 | `model/system/entities.go` | Menu, button and API RBAC | No organization/department/owner data-scope policy is represented |
| Cross-instance stale authorization | A01 | `controller/system/authorization_snapshot.go` | Atomic in-process snapshot replacement | No distributed invalidation mechanism |

## 4) Performance and Scaling Concerns

| Concern | Evidence | Current symptom | Scaling risk | Suggested improvement |
|---|---|---|---|---|
| Global mutation lock | `controller/system/transaction.go` | All writes pass through `authorizationMu.Lock()` | One slow mutation blocks unrelated mutations | Decouple transaction/audit from snapshot synchronization |
| Request-level audit writes | `controller/system/transaction.go` | Every completed route writes `OperationLog` | Database write volume grows with read traffic | Define audit policy, batch/async safely, archive and partition/retain logs |
| SQLite default | `.env.example` | Easy local startup | Concurrent writes and replica use are constrained | Make MySQL/PostgreSQL production guidance explicit; add supported migration testing for each target |

## 5) Fragile/High-Churn Areas

| Area | Why fragile | Churn signal | Safe change strategy |
|---|---|---|---|
| `controller/system/` | Authentication, authorization, audits, migrations and UI-facing APIs meet here | Latest template rebuild is `5702b12`; security integration tests are concentrated here | Extend through contract tests and preserve the route-meta registry |
| `ui/src/router/` and menu metadata | Dynamic routes must agree with database menu records and generated component keys | Route validation scripts are required by `Makefile` | Change manifest, server validation and navigation tests together |

## 6) [ASK USER] Questions

1. [ASK USER] Is XiRang intended to remain a single-tenant, single-instance starter, or must the next release support horizontally scaled production deployment?
2. [ASK USER] Should the framework prioritize rapid internal-business CRUD generation, or serve as a smaller security-focused admin core with optional modules?
3. [ASK USER] Which deployment targets must be first-class: local binary, Docker Compose, Kubernetes, and/or a managed database/object store?

## 7) Evidence

- `docs/development.md`
- `controller/system/authorization_snapshot.go`
- `controller/system/transaction.go`
- `migration/migrations.go`
- `tmp/FastapiAdmin/README.md`
