# XiRang

XiRang 是一个可直接用于新项目的前后端一体化后台管理模板。后端使用 Go、Gin、GORM，前端基于 Art Design Pro，生产构建会把 `ui/dist` 嵌入 Go 二进制。

## 息壤的由来

> `xirang`，亦即息壤，大概在我读小学时，父亲从外地回来，并带回来几本读物，其中一本是迅哥儿小时候最爱读的《山海经》，也是在那时，我第一次认识这个词语。
>
> 维基百科对其解释是：息壤是中国古代传说中的一种神物，所谓“息壤”就是自己可以自动生长的土壤。用“息壤”修筑的堤坝，洪水长一米，堤坝也自动长一米。
>
> 我将项目命名为`xirang`，亦是希望在自己不间断地学习积累之中，项目也能够越发成长，并有其丰富的力量。

## 内置能力

- 用户、角色、部门管理，以及用户多角色与数据范围（`ALL`/`DEPARTMENT_AND_CHILDREN`/`DEPARTMENT`/`SELF`）授权。
- 后端动态菜单、页面和按钮权限。
- API 资源发现、差异预览、一键同步与角色授权。
- 业务字典管理（含前端 `useDict` 复用 Hook）与受鉴权保护的业务文件管理（上传/检索/下载/删除）。
- 个人中心资料编辑、密码修改、活跃登录会话查看与单设备/全端下线。
- 操作日志（默认仅记录写操作）和历史日志清理。
- 网站名称、Logo、Favicon、语言、时区、首页和开放注册设置。
- Argon2id 密码、短期 Access Token、服务端 Refresh Session、Token 轮换、CSRF 防护与按 IP+账号双维度登录限流。
- SQLite（WAL 模式）开箱即用，同时支持 MySQL（附 `docker-compose.yml` 一键部署）。

这是全新的 v1 数据模型和 `/api/v1` 接口，不兼容旧版 XiRang 数据库或 action 风格接口。

## 环境要求

- Go 1.27.5+
- Node.js 20.19+，推荐 Node.js 22 LTS
- pnpm 8.8+

## 本地开发

安装前端依赖后，可用一条命令同时启动前后端并自动打开浏览器：

```bash
pnpm --dir ui install --frozen-lockfile
make preview
```

`make preview` 会先更新组件清单，将后端编译到系统临时目录，然后启动受监督的后端与 Art Design Pro 开发服务器。任一进程退出都会停止另一端，在终端报告最先退出进程的状态并让 Make 以失败状态退出；启动失败或收到 `INT`/`TERM` 信号时也会精确停止本次启动的进程并清理临时文件。

如果只需要调试后端，仍可运行：

```bash
make dev
```

需要分别观察两个进程时，也可以在两个终端中运行 `make dev` 与 `pnpm --dir ui dev`。

默认地址：

- 前端：http://localhost:3006
- 后端：http://localhost:8888
- 调试环境初始账号：`admin`
- 调试环境初始密码：`Admin@123456`

首次启动会创建 `data/xirang-v1.db`、超级管理员、系统菜单和核心 API 资源。正式环境必须显式配置安全密钥和初始密码，默认值会被拒绝。

## 配置

部署配置只从环境变量读取，业务品牌配置在系统设置页面维护。完整示例见 [.env.example](./.env.example)。

| 环境变量 | 默认值 | 说明 |
| --- | --- | --- |
| `SYSTEM_MODE` | `debug` | Gin 模式，生产使用 `release` |
| `SYSTEM_PORT` | `8888` | 服务端口 |
| `DATABASE_DRIVER` | `sqlite3` | `sqlite3` 或 `mysql` |
| `DATABASE_SOURCE` | `data/xirang-v1.db` | SQLite 路径或完整 MySQL DSN |
| `JWT_KEY` | 仅开发默认值 | 至少 32 字节 |
| `INITIAL_ADMIN_PASSWORD` | 仅开发默认值 | 12–128 个字符 |
| `ENABLE_REFERENCE_MENUS` | `true`（本地） | 设为 `false` 可一键隐藏仪表盘、模板、组件和功能示例菜单；源码保留 |
| `ENABLE_DEMO_DATA` | debug/test 开启，release 关闭 | 初始化演示部门、角色、禁用用户和字典；幂等补齐，不删除现有数据 |
| `TRUSTED_PROXIES` | 空 | 受信任反向代理的 IP/CIDR，多个值以逗号分隔；默认不信任转发头 |
| `UPLOAD_DIR` | `data/uploads/branding` | 品牌图片目录 |
| `BUSINESS_FILE_DIR` | `data/uploads/files` | 受鉴权保护的业务文件目录 |
| `COOKIE_SECURE` | `false` | 生产必须为 `true` |
| `ALLOWED_ORIGINS` | localhost/127.0.0.1 本地前端地址 | 精确 Origin 白名单，逗号分隔 |
| `EXPOSE_METRICS` | debug 开启，release 关闭 | 是否暴露 Prometheus 指标端点；生产应放在受信任网络后 |
| `EXPOSE_OPENAPI` | debug 开启，release 关闭 | 是否暴露 OpenAPI 文档端点；生产按需开启 |
| `AUDIT_READ_OPERATIONS` | `false` | 操作日志默认仅记录写操作；设为 `true` 时同时记录只读请求 |

## 构建与验证

```bash
make ui-check
make test
make test-e2e
make build
./xirang
```

`make test` 包含组件清单、菜单导航、示例数据、TypeScript、ESLint、Vitest、Go vet 和 race 测试。首次运行端到端测试前执行 `pnpm --dir ui exec playwright install chromium`；`make test-e2e` 会复用已运行的预览服务，未运行时自动执行 `make preview`。

使用一次性 MySQL 测试库验证同一套迁移：

```bash
XIRANG_TEST_MYSQL_DSN='user:password@tcp(127.0.0.1:3306)/xirang_test?charset=utf8mb4&parseTime=True&loc=UTC' make test-mysql
```

## 示例页面开关

Art Design Pro 的仪表盘、模板中心、组件中心和功能示例源码始终保留，便于参考；设置 `ENABLE_REFERENCE_MENUS=false` 后，它们的整个菜单树会被禁用，登录后不再展示。重新设为 `true` 并重启即可恢复，不删除菜单、权限记录或源码。

```bash
ENABLE_REFERENCE_MENUS=false make preview
```

容器镜像默认关闭示例菜单；本地 `make preview` 默认开启，也可按上例覆盖。

开发和测试环境默认会创建演示租户数据，包括部门、演示角色、18 个禁用用户和常用字典。演示用户不可登录，重复启动只补齐缺失记录；正式环境默认关闭，可通过 `ENABLE_DEMO_DATA=false` 明确保持关闭。

## 健康检查

- `GET /healthz`：进程存活检查。
- `GET /readyz`：数据库连接就绪检查。

`make build` 会先生成组件白名单并构建 Art Design Pro，然后生成包含前端资源的单个 `xirang` 可执行文件。

Docker 构建：

```bash
docker build -t xirang:local .
docker run --rm -p 8888:8888 -v xirang-data:/app/data \
  -e SYSTEM_MODE=release \
  -e COOKIE_SECURE=true \
  -e JWT_KEY='replace-with-at-least-32-random-bytes' \
  -e INITIAL_ADMIN_PASSWORD='replace-with-a-strong-password' \
  xirang:local
```

镜像默认以 `SYSTEM_MODE=release` 启动，未提供安全 JWT 密钥和管理员初始密码时会拒绝启动；生产环境应在 TLS 终止后保持 `COOKIE_SECURE=true`。

使用 Docker Compose 一键启动 XiRang + MySQL 8：

```bash
JWT_KEY='replace-with-at-least-32-random-bytes' \
INITIAL_ADMIN_PASSWORD='replace-with-a-strong-password' \
ALLOWED_ORIGINS='https://admin.example.com' \
docker compose up -d --build
```

## 开发新业务

1. 在 Gin 路由注册表中声明接口的名称、分组和访问类型。
2. 新增 Vue 页面后运行 `pnpm --dir ui routes:manifest`，提交更新后的组件清单。
3. 启动服务，在“系统管理 → API 管理”中点击“发现并同步”。
4. 审核新接口并启用，再到角色管理的 API 权限页签授权。
5. 在菜单管理中创建页面菜单并选择组件，随后在角色管理中授权菜单和按钮。

详细规则见 [开发指南](./docs/development.md) 和 [API 约定](./docs/api.md)。

## 目录

```text
cmd/xirang/       业务模块脚手架 CLI
config/           部署级环境配置与启动安全校验
global/           共享基础模型定义
model/            auth、system 的持久化实体
controller/       HTTP 路由处理、认证授权、审计与系统管理
routes/           RouteMeta 路由元数据注册表与应用入口
modules/          编译期业务模块注册表
middleware/       请求 ID、安全响应头与 CORS 中间件
public/           数据库、请求事务、数据范围、密码哈希与 HTTP 工具
migration/        版本化迁移与种子数据
test/             仓库架构约束测试
ui/               Art Design Pro 前端
ui/dist/          前端生产构建产物，由 Go Embed 打包
docs/             二次开发文档
```

旧版 vue-pure-admin 已在本地移动到 `tmp/vue-pure-admin`，不属于交付内容；需要回看时也可以使用 Git 历史。
