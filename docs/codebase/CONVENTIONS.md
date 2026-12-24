# Coding Conventions

## 1) Naming Rules

| Item | Rule | Example | Evidence |
|---|---|---|---|
| Go files | Lowercase snake_case for multiword files | `api_resources.go` | `controller/system/` |
| Go functions | Exported PascalCase; unexported camelCase | `NewApplication`, `buildAuthorizationSnapshot` | `routes/a_enter.go`, `controller/system/authorization_snapshot.go` |
| Go types | PascalCase | `APIResource`, `RefreshSession` | `model/system/entities.go`, `model/auth/refresh_session.go` |
| Environment variables | Upper snake case | `DATABASE_SOURCE`, `ENABLE_REFERENCE_MENUS` | `.env.example` |
| Vue source | Vue SFCs use `index.vue` in feature folders; TS uses camelCase functions | `views/system/operation-log/index.vue` | `ui/src/views/system/` |

## 2) Formatting and Linting

- Go formatting is expected through the standard Go toolchain; no repository-level `golangci-lint` configuration was found.
- Frontend linting uses ESLint; formatting scripts include Prettier and Stylelint.
- `make ui-check` runs manifest/navigation/demo checks, `vue-tsc`, ESLint and Vitest; `make test` adds `go vet` and `go test -race`.

## 3) Import and Module Conventions

- Go imports use full module paths such as `github.com/eryajf/xirang/...` for local packages.
- Vue uses the `@` alias for `ui/src`, configured in `ui/vite.config.ts`.
- Route registrations take a handler map and avoid controller imports in route declaration packages.

## 4) Error and Logging Conventions

- Handlers use common response helpers (`ok`, `fail`, `bind`) and include a request ID in error envelopes.
- The application uses the standard `log` package during bootstrap/shutdown; request audit data is persisted as `OperationLog`.
- Password hashes and refresh token hashes have JSON exclusion tags; no general structured logging or documented redaction policy was found.

## 5) Testing Conventions

- Go tests are colocated as `*_test.go`; broader architecture checks live in `test/`.
- Vue component tests are colocated (`index.spec.ts`); Playwright smoke tests live in `ui/tests/e2e/`.
- No coverage threshold is configured.

## 6) Evidence

- `Makefile`
- `ui/eslint.config.mjs`
- `ui/package.json`
- `controller/system/http.go`
- `model/system/entities.go`
