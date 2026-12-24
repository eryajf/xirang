# Testing Patterns

## 1) Test Stack and Commands

- Backend: Go standard testing, `go vet`, and race detection.
- Frontend: Vitest with Vue Test Utils and Playwright.
- Database integration: a MySQL migration/seed test is enabled only when `XIRANG_TEST_MYSQL_DSN` is set.

```bash
make test
make test-e2e
XIRANG_TEST_MYSQL_DSN='...' make test-mysql
pnpm --dir ui test:unit
```

## 2) Test Layout

- Go unit/integration tests: colocated under `config/` and `controller/system/` as `*_test.go`.
- Architecture checks: `test/architecture_test.go`.
- UI unit tests: colocated `*.spec.ts` files under `ui/src/`.
- Browser tests: `ui/tests/e2e/smoke.spec.ts`.

## 3) Test Scope Matrix

| Scope | Covered? | Typical target | Notes |
|---|---|---|---|
| Unit | Yes | Config validation, security utilities, Vue components | Backend and UI both have colocated tests |
| Integration | Yes | HTTP security flow, database migrations, audit transactions | MySQL path requires explicit DSN |
| E2E | Yes | Browser login/session restoration and protected route smoke flow | Playwright prerequisite documented in README |

## 4) Mocking and Isolation Strategy

- Backend tests initialize application/database fixtures from code; the MySQL suite is separately opt-in.
- UI tests use Vitest's configured jsdom environment and Vue Test Utils.
- Runtime routes/components are validated from generated manifests rather than mocked dynamic imports.

## 5) Coverage and Quality Signals

- Coverage tool and threshold: [TODO] no coverage command or threshold was found.
- CI runs `make test build`; it does not run Playwright, Docker build, or MySQL integration.
- Current local verification was blocked by host toolchain inconsistency: Homebrew Node misses `libllhttp.9.3.dylib`; Node 22 then hit a sandbox-denied `tsx` IPC socket; Go compiler 1.26.2 conflicts with cached standard-library objects marked 1.26.3.

## 6) Evidence

- `Makefile`
- `.github/workflows/ci.yml`
- `controller/system/security_integration_test.go`
- `controller/system/mysql_integration_test.go`
- `ui/vitest.config.ts`
- `ui/tests/e2e/smoke.spec.ts`
