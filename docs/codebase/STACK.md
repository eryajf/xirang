# Technology Stack

## 1) Runtime Summary

| Area | Value | Evidence |
|---|---|---|
| Primary languages | Go and TypeScript/Vue SFC | `go.mod`, `ui/package.json` |
| Runtime + version | Go 1.27.5; Node.js >=20.19 (Node 22 used in CI) | `go.mod`, `ui/package.json`, `.github/workflows/ci.yml` |
| Package manager | Go modules and pnpm 10.15.1 | `go.mod`, `ui/package.json` |
| Module/build system | Go build embeds Vite output; Vite builds the Vue application | `main.go`, `Makefile`, `ui/vite.config.ts` |

## 2) Production Frameworks and Dependencies

| Dependency | Version | Role in system | Evidence |
|---|---:|---|---|
| Gin | 1.12.0 | HTTP routing and middleware | `go.mod` |
| GORM | 1.31.2 | Persistence access and migrations | `go.mod`, `migration/migrations.go` |
| SQLite / MySQL drivers | 1.11.0 / 1.6.0 | Default embedded database and optional MySQL | `go.mod`, `.env.example` |
| golang-jwt/jwt | 5.4.0 | Signed access tokens | `go.mod`, `controller/system/security.go` |
| golang.org/x/crypto | 0.58.0 | Argon2id password hashing | `go.mod`, `public/security/password.go` |
| Vue / Vue Router / Pinia | 3.5 / 4.5 / 3.0 | Admin UI, routing, client state | `ui/package.json` |
| Element Plus | 2.11.2 | UI component library | `ui/package.json` |
| Axios | 1.12.2 | Browser HTTP transport | `ui/package.json` |

## 3) Development Toolchain

| Tool | Purpose | Evidence |
|---|---|---|
| Make | Backend/frontend checks, build, preview, container build | `Makefile` |
| ESLint, Prettier, Stylelint | Frontend linting and formatting | `ui/package.json`, `ui/eslint.config.mjs` |
| vue-tsc | Vue TypeScript checking | `ui/package.json`, `Makefile` |
| Vitest and Playwright | UI unit and browser smoke tests | `ui/package.json`, `ui/vitest.config.ts`, `ui/playwright.config.ts` |
| Go vet and race detector | Go static checking and tests | `Makefile` |

## 4) Key Commands

```bash
pnpm --dir ui install --frozen-lockfile
make ui-check
make test
make test-e2e
make build
docker build -t xirang:local .
```

## 5) Environment and Config

- Config sources: process environment, `.env.example`, `config/config.go`, persisted system settings.
- Required production security values: `JWT_KEY` and `INITIAL_ADMIN_PASSWORD`; `SYSTEM_MODE=release` rejects development defaults.
- Database selection: `DATABASE_DRIVER` and `DATABASE_SOURCE`; supported values are SQLite and MySQL.
- Deployment constraints: the final image embeds `ui/dist`, runs non-root, and persists `/app/data`.

## 6) Evidence

- `go.mod`
- `ui/package.json`
- `Makefile`
- `Dockerfile`
- `.env.example`
