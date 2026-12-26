# Codebase Concerns

## 1) Remaining Operational Priorities

| Severity | Concern | Evidence | Impact | Suggested action |
|---|---|---|---|---|
| Medium (multi-instance only) | Authorization snapshots refresh locally on commit and converge across replicas on a 5-second interval | `controller/system/auth.go`, `controller/system/authorization_snapshot.go` | Up to 5 seconds of stale permission state on sibling replicas in multi-instance deployments | Add Redis pub/sub or gateway revocation if immediate cross-replica revocation is required |
| Medium | Production observability uses lightweight process metrics without distributed tracing or structured JSON log aggregation | `controller/system/observability.go`, `main.go` | Sufficient for single-node/small-team deployments, limited for large multi-service observability stacks | Add OpenTelemetry / slog JSON output when deploying into a centralized observability stack |
| Low | Account MFA (TOTP/WebAuthn) and password reset email flow are not bundled | `routes/auth/register.go`, `controller/system/auth.go` | Password resets are administrator-driven via `POST /api/v1/users/:id/reset-password` | Add TOTP MFA and SMTP/email reset only if required by external-facing deployments |

## 2) Built-in Safeguards

- **Global lock contention**: Reads execute lock-free against immutable `atomic.Value` snapshots and stream file downloads without response buffering.
- **Audit write amplification**: Operation logs record mutations by default (`AUDIT_READ_OPERATIONS=false`), preventing read traffic from flooding `operation_logs`.
- **Login & registration throttling**: Login uses per-IP aggregate login caps alongside `(ip, username)` rate limiting and bounded cleanup on registration attempts.
- **Asset & file lifecycle**: Brand cleanup targets only `LOGO` and `FAVICON` assets. Deleting an uploader sets the uploader reference to NULL.
- **Data scope enforcement**: Handlers enforce caller data scope on `createUser`/`updateUser` target departments and prevent non-super role `dataScope` escalation.
- **SQLite & MySQL pooling**: SQLite uses WAL mode. Both databases use bounded connection pools.
