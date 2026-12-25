# Codebase Concerns

## 1) Remaining Operational Priorities

| Severity | Concern | Evidence | Impact | Suggested action |
|---|---|---|---|---|
| Medium (multi-instance only) | Authorization snapshots refresh locally on commit and converge across replicas on a 5-second interval | `controller/system/auth.go`, `controller/system/authorization_snapshot.go` | Up to 5 seconds of stale permission state on sibling replicas in multi-instance deployments | Add Redis pub/sub or gateway revocation if immediate cross-replica revocation is required |
| Medium | Production observability uses lightweight process metrics without distributed tracing or structured JSON log aggregation | `controller/system/observability.go`, `main.go` | Sufficient for single-node/small-team deployments, limited for large multi-service observability stacks | Add OpenTelemetry / slog JSON output when deploying into a centralized observability stack |
| Low | Account MFA (TOTP/WebAuthn) and password reset email flow are not bundled | `routes/auth/register.go`, `controller/system/auth.go` | Password resets are administrator-driven via `POST /api/v1/users/:id/reset-password` | Add TOTP MFA and SMTP/email reset only if required by external-facing deployments |

## 2) Resolved Hardening Items

- **Lean single-layer backend**: Removed legacy hollow placeholder packages (`logic/`, `service/`, `example/`, empty DTO/route stubs); new business modules generated via `cmd/xirang` write directly to `model/`, `controller/`, `routes/`, and `modules/`.

- **Global lock contention**: Removed `authorizationMu` from read paths and from CPU/IO-heavy endpoints (`auth.login`, `auth.register`, `file.upload`, `settings.asset.upload`). Reads execute lock-free against immutable `atomic.Value` snapshots and stream file downloads without response buffering.
- **Audit write amplification**: Operation logs now record mutations by default (`AUDIT_READ_OPERATIONS=false`), preventing read traffic from flooding `operation_logs`.
- **Login & registration throttling**: Added per-IP aggregate login caps alongside `(ip, username)` rate limiting and bounded cleanup on registration attempts.
- **Asset & file lifecycle**: Scoped brand asset cleanup strictly to `LOGO`/`FAVICON`, added `DELETE /api/v1/files/:id` and a File Management UI page, hid `storedName` from JSON, and switched `SystemAsset.Uploader` to `ON DELETE SET NULL`.
- **Data scope enforcement**: Enforced caller data scope on `createUser`/`updateUser` target departments and prevented non-super role `dataScope` escalation.
- **SQLite & MySQL pooling**: Enabled SQLite WAL mode and configured SQL connection pool bounds for both SQLite and MySQL; added `docker-compose.yml` for out-of-the-box MySQL deployment.
