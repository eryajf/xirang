# XiRang 开发约定

本文件适用于整个仓库。XiRang 是 Go + Gin + GORM 和 Vue 3 + TypeScript 的一体化后台模板。日常命令均从仓库根目录执行。部署配置见 [README](./README.md)，权限与模块接入见 [开发指南](./docs/development.md)。

## 本地开发

- 使用 Go 1.27.5+、Node.js 22 和 pnpm 10.15.1（见 `ui/package.json`）。首次运行 `make ui-install`，按锁文件安装依赖。
- `make preview` 同时启动前端（3006）和后端（8888），自动打开浏览器。只看核心菜单用 `make preview-core`。分开调试时在两个终端分别运行 `make dev` 和 `pnpm --dir ui dev`。
- 首次启动默认创建 SQLite 数据库 `data/xirang-v1.db` 并初始化管理员。需要切换数据库时按 [.env.example](./.env.example) 设置环境变量。不要提交真实密钥、数据库或上传文件。
- `make build` 先构建 `ui/dist`，再将其嵌入根目录的 `xirang` 二进制。不要直接修改构建产物。

## 后端

- Go 代码用 `gofmt` 格式化。沿用现有目录，实体放在 `model/<模块>`，请求处理放在 `controller/<模块>`，路由放在 `routes/<模块>`，编译期注册放在 `modules/`。不要恢复旧的 `internal/admin` 结构。
- 所有 `/api/v1` 接口通过 `RouteMeta` 声明名称、分组、方法、路径和访问类型。新增业务权限接口使用 `PERMISSIONED`，禁止在数据库里手改路由信息。
- 列表、详情和写操作使用一致的数据范围。先按当前用户权限查找目标，再读写。前端隐藏按钮不能代替后端鉴权。
- 模块处理函数通过 `common.RequestDB(c, db)` 加入请求事务。检查数据库错误，返回错误响应后立即结束处理。表结构变更沿用 `migration/` 的版本化迁移或模块的 `Migrate` 钩子，兼顾 SQLite 和 MySQL，种子数据可重复执行。
- 复用 `public/tools` 或模块已有的响应封装。遵循 [API 约定](./docs/api.md)，分页返回 `records/current/size/total`，失败使用对应 HTTP 状态码和稳定的 `error.key`。变更字段时同步更新前端类型与接口文档。

## 前端

- 使用 Vue 3 单文件组件和 `<script setup lang="ts">`。遵循 `ui/.prettierrc` 和 ESLint 配置，缩进 2 空格、单引号、无分号、无尾逗号，行宽 100。跨目录引用用 `@/`，纯类型用 `import type`。
- 管理页参考 [角色管理](./ui/src/views/system/role/index.vue)。沿用 `system-management-page` 布局和现有主题样式，页头用 `SystemPageHeader`，列表复用 `useTable`、`ArtTableHeader` 和 `ArtTable`。按钮用 `v-auth` 绑定菜单中的权限标识。
- 接口及请求、响应类型集中在 `ui/src/api/`，统一通过 `@/utils/http` 处理认证、刷新和 CSRF。不要在页面单独实现令牌刷新或将 Access Token 写入本地存储。业务字典复用 `useDict(code)`。

## 新增业务模块

1. 模块名用小写短横线格式。先用 `go run ./cmd/xirang module init asset-center --dry-run` 预览文件，去掉 `--dry-run` 生成骨架，再补全实体、迁移、接口和页面。
2. 新增、移动或删除页面后运行 `make ui-manifest`，同步提交 `ui/component-manifest.json` 和 `ui/public/component-manifest.json`。不要手改清单。
3. 重启服务，在「系统管理 → API 管理」发现并同步、审核启用接口，再给角色分配 API 权限。在菜单管理中创建页面和按钮，单独授权。例子中 `ui/src/views/asset-center/index.vue` 对应组件键 `/asset-center`。

## 自动化测试

**只有用户明确要求运行自动化测试时才执行，并遵守指定范围。** 默认只核对改动和相关配置，交付时说明哪些测试未运行。注意 `make ui-check` 也会执行单测。

| 范围 | 命令 | 说明 |
| --- | --- | --- |
| Go 单个用例 | `go test ./controller/system -run '^TestLoginLimiterWindowAndSuccess$' -count=1` | 按需替换包路径和用例名 |
| 前端单个文件 | `pnpm --dir ui exec vitest run src/views/system/role/permission-utils.spec.ts` | 全部单测用 `pnpm --dir ui test:unit` |
| 前端综合检查 | `make ui-check` | 检查组件清单、菜单导航和演示数据，再由 Vite 构建并生成自动导入声明，最后执行类型检查、ESLint 和 Vitest |
| 常规 CI 检查 | `make test` | 先执行前端综合检查，再执行 `go vet ./...` 和 `go test -race ./...`。CI 还会执行 `make build` |
| 浏览器冒烟测试 | `make test-e2e` | 首次使用可运行 `pnpm --dir ui exec playwright install chromium`。默认复用或启动本地预览，依赖调试环境的默认管理员账号 |
| MySQL 迁移和初始化 | `make test-mysql` | 仅将 `XIRANG_TEST_MYSQL_DSN` 指向独立测试库。设置后常规 Go 全量测试也会执行该用例，未设置时该用例跳过 |

Go 用例放在对应包的 `*_test.go`，架构约束放在 `test/`。前端单测放在源码旁的 `*.spec.ts`，Playwright 用例放在 `ui/tests/e2e/`。修复缺陷时优先补能复现问题的用例，权限变更同时覆盖允许和拒绝两条路径。
