<div align="center">
<h1>XiRang · 息壤</h1>

[快速开始](#快速开始) · [部署方式](#部署方式) · [二次开发](#二次开发)

[![Auth](https://img.shields.io/badge/Auth-eryajf-ff69b4)](https://github.com/eryajf)
[![Go Version](https://img.shields.io/github/go-mod/go-version/eryajf/xirang)](./go.mod)
[![CI](https://github.com/eryajf/xirang/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/eryajf/xirang/actions/workflows/ci.yml)
[![Stars](https://img.shields.io/github/stars/eryajf/xirang)](https://github.com/eryajf/xirang/stargazers)
[![访问量](https://hits.sh/github.com/eryajf/xirang.svg)](https://hits.sh/github.com/eryajf/xirang/)
[![License](https://img.shields.io/github/license/eryajf/xirang)](./LICENSE)

<p>🌱 基于 Go 和 Vue 3 的一体化管理后台，简单上手，单文件部署 🌱</p>

<img src="https://cdn.jsdelivr.net/gh/eryajf/tu@main/img/image_20240420_214408.gif" width="800" height="3" alt="">
</div>

XiRang 内置用户、权限、菜单和日志等基础功能，方便你直接开始业务开发。本地默认使用 SQLite，无需单独安装数据库。部署时，前端资源会嵌入 Go 可执行文件。

## 息壤的由来

> `xirang`，亦即息壤，大概在我读小学时，父亲从外地回来，并带回来几本读物，其中一本是迅哥儿小时候最爱读的《山海经》，也是在那时，我第一次认识这个词语。
>
> 维基百科对其解释是：息壤是中国古代传说中的一种神物，所谓“息壤”就是自己可以自动生长的土壤。用“息壤”修筑的堤坝，洪水长一米，堤坝也自动长一米。
>
> 我将项目命名为`xirang`，亦是希望在自己不间断地学习积累之中，项目也能够越发成长，并有其丰富的力量。

## 功能特性

- **组织与权限**：管理用户、角色和部门，按角色分配菜单、按钮、接口权限和数据范围。
- **接口管理**：自动发现后端接口，预览变更，审核启用后再授权。
- **业务工具**：维护数据字典，按权限上传、检索、下载和删除文件。
- **账号安全**：支持登录限流、令牌自动刷新、查看登录设备和远程下线。
- **操作审计**：查询和清理操作日志，默认记录写操作。
- **系统设置**：自定义网站名称、图标、语言、时区和首页，控制是否开放注册。

## 技术栈

| 模块 | 技术选型 |
| --- | --- |
| 后端 | Go、Gin、GORM |
| 前端 | Vue 3、TypeScript、Element Plus、Pinia、Vite |
| 数据库 | SQLite、MySQL |

## 快速开始

准备好 Go 1.27.5+、Node.js 22、pnpm 10.15.1 和 Make，在仓库根目录执行：

```bash
make ui-install  # 安装前端依赖
make ui-build    # 首次启动前生成 Go 需要嵌入的 ui/dist
make preview     # 启动前后端并打开浏览器
```

后续开发直接运行 `make preview`。只想查看核心功能时，改用 `make preview-core` 隐藏示例菜单。

- 前端地址：[http://localhost:3006](http://localhost:3006)
- 后端地址：[http://localhost:8888](http://localhost:8888)
- 本地调试账号：`admin`，初始密码：`Admin@123456`

首次启动会在 `data/xirang-v1.db` 创建数据库，并初始化管理员、菜单和接口资源。

## 部署方式

生产环境请使用独立数据库和数据目录，通过 HTTPS 反向代理访问服务的 `8888` 端口。以下三种方式都需要先设置环境变量：

```bash
export SYSTEM_MODE=release
export COOKIE_SECURE=true
export ALLOWED_ORIGINS='https://admin.example.com'  # 替换为实际访问地址
export JWT_KEY="$(openssl rand -hex 32)"
export INITIAL_ADMIN_PASSWORD="$(openssl rand -hex 16)"
```

首次部署时生成并妥善保存密钥和初始密码，后续部署复用已保存的值。初始密码仅在创建管理员时生效。其他配置见 [.env.example](./.env.example)。

### 二进制部署

```bash
make ui-install
make build
./xirang
```

构建产物为仓库根目录的 `xirang`。默认数据库和上传文件保存在运行目录的 `data/` 下，更新程序时请保留该目录。

### Docker 部署（SQLite）

```bash
docker build -t xirang:local .
docker run -d --name xirang -p 127.0.0.1:8888:8888 \
  -v xirang-data:/app/data \
  -e JWT_KEY -e INITIAL_ADMIN_PASSWORD -e ALLOWED_ORIGINS \
  xirang:local
```

### Docker Compose 部署（MySQL）

首次部署前为 MySQL 设置独立密码并妥善保存。已有数据库请使用原密码。

```bash
export MYSQL_PASSWORD="$(openssl rand -hex 24)"
export MYSQL_ROOT_PASSWORD="$(openssl rand -hex 24)"
docker compose up -d --build
```

部署后可通过 `GET /healthz` 检查服务是否存活，通过 `GET /readyz` 检查数据库连接是否就绪。

## 二次开发

以资产管理为例，先预览将要创建的文件，再生成后端代码和 Vue 页面：

```bash
go run ./cmd/xirang module init asset-center --dry-run
go run ./cmd/xirang module init asset-center
make ui-manifest
```

重启服务后，在「系统管理 → API 管理」中发现、同步并审核新接口。在菜单管理中创建页面，选择 `/asset-center` 组件，再为角色分配菜单、按钮和接口权限。

- `model/`、`controller/`、`routes/`：数据模型、请求处理和路由注册。
- `modules/`、`migration/`：业务模块注册、数据库迁移和初始化数据。
- `ui/src/views/`、`ui/src/api/`：前端页面和接口请求。

[开发指南](./docs/development.md) · [API 约定](./docs/api.md) · [目录结构](./docs/codebase/STRUCTURE.md) · [测试命令与环境准备](./AGENTS.md#自动化测试)

## 致谢

感谢 [Art Design Pro](https://github.com/Daymychen/art-design-pro) 提供前端模板和示例组件。

## 开源协议

本项目采用 [MIT License](./LICENSE)。
