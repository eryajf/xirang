# `/api/v1` 接口约定

## 响应

成功响应：

```json
{
  "code": 200,
  "msg": "success",
  "data": {},
  "requestId": "request-id"
}
```

失败响应使用真实 HTTP 状态码，客户端只依赖 `error.key` 分支，不解析中文提示文本。

分页响应的 `data` 固定为：

```json
{
  "records": [],
  "current": 1,
  "size": 20,
  "total": 0
}
```

## 主要资源

| 资源 | 路径 |
| --- | --- |
| 登录、刷新、登出、个人资料、活跃会话和动态路由 | `/api/v1/auth/*`（含 `PUT /me`、`GET/DELETE /sessions`） |
| 用户 | `/api/v1/users` |
| 角色及双页签权限 | `/api/v1/roles` |
| 部门 | `/api/v1/departments` |
| 菜单和组件白名单 | `/api/v1/menus`、`/api/v1/menu-components` |
| API 资源发现与同步 | `/api/v1/api-resources` |
| 操作日志（默认仅记写操作） | `/api/v1/operation-logs` |
| 系统设置 | `/api/v1/system/settings` |
| 业务字典管理与读取 | `/api/v1/dictionary-types`、`/api/v1/dictionaries/:code` |
| 业务文件管理 | `/api/v1/files`（上传/列表/下载/删除） |
| 公开品牌设置 | `/api/v1/public/system-settings` |

角色菜单权限和 API 权限独立保存。读取权限时返回各自的 version/ETag；写入必须携带对应 `If-Match`，冲突返回 HTTP 409，不会覆盖另一个页签的修改。

API 同步必须先读取差异预览，再把返回的 fingerprint 提交给 reconcile；运行时快照已变化时返回 HTTP 409，客户端必须重新预览。

未知 `/api` 路径返回 JSON 404，已知路径使用错误方法返回 JSON 405。只有接受 HTML 的非 API GET/HEAD 深链才会回退到前端 `index.html`。
