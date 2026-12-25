# XiRang 二次开发指南

## 权限模型

### 资源级安全边界

用户列表和用户详情、更新、删除、禁用、密码重置、角色分配使用同一数据范围策略。新增涉及用户或部门归属的接口必须先通过资源范围查询，再执行读取或写入，不能只依赖 URL 中的 ID。

角色菜单和 API 权限属于高风险平台能力，默认仅超级管理员可以读取和修改。普通管理员可以管理业务用户，但不能通过角色权限接口扩大自己的授权闭包。

普通管理员分配角色时，目标角色的启用 API 权限和数据范围都不能超过操作者自身的有效授权；超级管理员不受此限制。

登录失败按 IP 与账号组合限流；生产环境还应在反向代理或网关层增加共享限流和告警。`/metrics` 与 `/openapi.json` 在 release 模式默认关闭，可通过 `EXPOSE_METRICS`、`EXPOSE_OPENAPI` 显式开启。

登录限流缓存最多保存 10,000 个 IP/账号组合，每分钟在请求到来时清理过期组合。容量耗尽时，新组合返回 429，已有组合继续使用各自的限流窗口；成功校验密码后释放该组合。

权限快照在本进程内的授权变更提交后立即更新，并在后续读请求中按短周期从数据库刷新，以便独立部署的多个实例最终收敛。需要强一致撤权时，应在网关增加共享会话/权限失效通道。

用户可以关联多个启用角色，最终菜单、按钮和 API 权限取并集。`super_admin` 是受保护的系统角色：不能删除、停用或修改编码，平台始终要求至少保留一位启用的超级管理员。

菜单支持五种类型：

- `DIRECTORY`：路由目录，仅负责组织子页面。
- `PAGE`：本地 Vue 页面，组件必须存在于组件白名单。
- `IFRAME`：HTTPS 内嵌页面。
- `EXTERNAL`：HTTPS 外部链接。
- `BUTTON`：页面内操作标识，只能直接挂在 `PAGE` 下。

API 访问类型：

- `PUBLIC`：登录、公开设置等匿名接口。
- `AUTHENTICATED`：登录后即可访问。
- `PERMISSIONED`：必须分配给角色并处于 `ACTIVE`。
- `INTERNAL`：仅超级管理员控制面使用。

## 新增后端接口

所有 `/api/v1` 路由都必须通过统一注册函数声明元数据。路由运行时快照是 method、path 和访问类型的唯一事实来源，平台不能手工创建或修改这些字段。

新增路由后进入 API 管理执行“发现并同步”：

- 新权限接口进入 `PENDING_REVIEW`，默认拒绝访问。
- method/path 变化会形成一个新接口，旧接口变为 `OFFLINE`。
- 重新出现的接口仍需审核，不会自动恢复历史授权。
- 公共、登录态和内部接口会展示，但不能分配角色。

## 生成业务模块骨架

从仓库根目录执行以下命令，使用 lower-kebab 名称生成一个可编译的后端分层骨架、Vue 页面、路由声明和编译期模块适配器：

```bash
go run ./cmd/xirang module init asset-center
```

先确认将要生成的文件而不写入磁盘：

```bash
go run ./cmd/xirang module init asset-center --dry-run
```

生成器拒绝路径穿越、非小写 kebab 名称、核心保留名称和已存在文件。它会按精简单层约定创建 `model/<name>/entities.go`、`controller/<name>/handlers.go`、`routes/<name>/register.go`、`modules/<name>.go` 以及 `ui/src/views/<name>/index.vue`。`module.Definition` 同时提供可选 `Migrate(*gorm.DB) error` 钩子与 `registrar.DB()`，在请求内可通过 `common.RequestDB(c, db)` 自动加入框架事务，并使用 `public/tools.OK` 输出统一响应包。`modules/<name>.go` 是编译期适配器：Go 构建时通过 `init` 显式注册该模块，运行时不会扫描目录、加载插件或执行外部代码。

前端业务页如需读取字典项，可直接使用 `useDict(code)`（位于 `ui/src/hooks/business/useDict.ts`），它内置轻量内存缓存并自动对接 `/api/v1/dictionaries/:code`。

生成后按以下顺序接入：

1. 补全实体、迁移和控制器处理函数；保留 `routes/<name>/register.go` 中的 `RouteMeta` 声明作为 API 权限发现的唯一来源。
2. 执行 `pnpm --dir ui routes:manifest`，提交组件清单更新；创建 `PAGE` 菜单时使用生成的 `/<name>` 组件键。
3. 重启服务，在“系统管理 → API 管理”中发现并审核新接口，再分配给角色。
4. 在菜单管理中创建页面菜单和按钮权限；不要在数据库中手工创建或修改 API 的 method/path。

## 新增前端页面

页面放入 `ui/src/views`，组件键按以下规则生成：

```text
src/views/system/example/index.vue -> /system/example
src/views/report.vue               -> /report
```

生成并检查清单：

```bash
pnpm --dir ui routes:manifest
pnpm --dir ui routes:check
```

清单同时写入 `ui/component-manifest.json` 和 `ui/public/component-manifest.json`。前端动态加载器与后端菜单校验都只接受清单中的 canonical key。

## 示例页面开关

示例源码不会被构建脚本删除。通过 `ENABLE_REFERENCE_MENUS=false` 可以在启动时关闭仪表盘、模板中心、组件中心和功能示例的完整菜单树；对应页面不会下发给任何用户。重新设置为 `true` 后重启即可恢复。

本地预览默认开启示例：

```bash
make preview
```

关闭示例：

```bash
ENABLE_REFERENCE_MENUS=false make preview
```

## 启动演示数据

debug 和 test 模式默认启用 `ENABLE_DEMO_DATA`，首次启动会创建演示角色、18 个禁用演示用户、部门关系和常用字典。演示账号不能登录，也不会覆盖已有业务数据；重复启动只按稳定 code 补齐缺失记录。release 模式默认关闭，可在开发或测试环境通过 `ENABLE_DEMO_DATA=true` 显式开启。

演示用户的初始密码使用独立随机值生成哈希后丢弃明文，启用账号前需要通过密码重置设置新密码。开启演示初始化时，也会修复早期版本生成的可推导密码并使旧会话失效；管理员已经修改过的密码保持不变。关闭演示初始化不会删除已有数据。

## 会话与前端请求

- Access Token 仅保存在 Pinia 内存状态，通过 `Authorization: Bearer` 发送。
- Refresh Token 位于 HttpOnly Cookie，JavaScript 不可读取。
- 非只读请求自动携带 `X-CSRF-Token`。
- 并发 401 只执行一次刷新，其余请求等待后重放一次。
- 用户状态、角色或权限变化会增加 `auth_version`，旧 Access Token 随即失效。

## 系统设置边界

系统设置只保存品牌和业务行为。数据库连接、JWT 密钥、监听地址、Cookie 安全属性等部署信息只能通过环境变量修改。

Logo/Favicon 可以上传到本地持久化目录，也可填写 HTTPS URL。服务端不会主动抓取外部图片；不接受 SVG，单文件最大 2 MiB。

## 发布检查

```bash
make ui-check
go vet ./...
go test -race ./...
make build
```

发布时必须同步发布二进制和数据库迁移版本。首版按单实例设计，多实例部署前需要增加权限快照和系统设置的跨实例广播。

容器编排可使用 `/healthz` 作为存活探针、`/readyz` 作为就绪探针。生产镜像默认启用 release 模式，必须通过环境变量提供 JWT 密钥与管理员初始密码。

演示角色的菜单/API 授权和演示用户的角色绑定仅在创建时初始化；重启不会恢复管理员主动撤销的关系。升级前已存在的演示角色保留当前授权，不自动补授权。API 授权初始化使用持久化标记，可在启动中断后继续完成。

运行时 API 的 code 不变而 method/path 变化时，启动会复用原资源 ID、保留自定义名称和历史授权，将路由信息更新并转为 PENDING_REVIEW。管理员审核启用后原授权才重新生效；重启不会自动启用。
