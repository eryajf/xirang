# XiRang 二次开发指南

## 权限模型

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
