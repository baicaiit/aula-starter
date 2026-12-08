# Aula Starter

**[Aula](https://github.com/duxweb/aula)** 官方项目启动模板——**AI 驱动的 Go 后台开发框架**，内置 Runa 微内核、Oro 泛型 ORM、免编译 Lumi JSON 管理端与 6 大官方业务模块。

<p align="center">
  <a href="https://duxweb.github.io/aula/zh-cn/">中文文档</a> ·
  <a href="https://duxweb.github.io/aula/">Docs</a> ·
  <a href="https://duxweb.github.io/lumi/demo/">在线演示</a> ·
  <a href="https://github.com/duxweb/aula">Aula 核心仓库</a> ·
  <a href="https://github.com/duxweb/aula-modules">官方模块仓库</a>
</p>

<p align="center">
  <a href="./README.md">English</a> | <strong>简体中文</strong>
</p>

<p align="center">
  <a href="https://github.com/duxweb/aula-starter/actions/workflows/ci.yml"><img alt="CI" src="https://github.com/duxweb/aula-starter/actions/workflows/ci.yml/badge.svg"></a>
  <img alt="Go" src="https://img.shields.io/badge/go-1.27+-00ADD8.svg">
  <img alt="License" src="https://img.shields.io/badge/license-MIT-black.svg">
</p>

---

## 快速开始

环境要求：**Go 1.27+**，无需 Node.js 与前端构建环境。

```bash
git clone https://github.com/duxweb/aula-starter.git
cd aula-starter
go run .
```

浏览器打开 `http://localhost:8080/admin` 完成首次可视化安装向导：
1. 选择 **SQLite**（默认 `storage/aula.sqlite`）、**MySQL 8+** 或 **PostgreSQL 15+** 并测试连接。
2. 创建超级管理员账号。
3. 系统以最小权限写入 `config/database.toml`、自动建表迁移并重启进入管理后台。

### 默认访问地址

| 路径 | 用途 |
| --- | --- |
| `/` | 默认欢迎页（可在业务模块中通过 `kit.Web().Get("/{$}", ...)` 接管首页） |
| `/admin` | Lumi JSON 管理后台（单二进制内嵌 React 前端） |
| `/api/admin/docs` | 管理端 OpenAPI 3.1 交互文档（Scalar UI） |
| `/api/admin/openapi.json` | 管理端 OpenAPI 3.1 原始 Schema |
| `/api/docs` | 对外客户端 API 的 OpenAPI 3.1 文档（`kit.API()`） |

---

## 目录结构

```text
aula-starter/
├── main.go              # 应用入口，装配 Runa 基础组件与 Aula
├── modules.gen.go       # 模块注册清单（由 aula CLI 自动维护）
├── aula.modules.json    # 已安装的官方模块版本清单
├── frontend.go          # Lumi 前端基础包与静态资源配置
├── plugins.go           # Ed25519 签名进程插件配置
├── app/                 # 自定义 Go 业务模块目录（aula gen module 生成）
├── public/admin/        # 可选前端静态/JSON 页面覆写目录（挂载于 /admin/）
├── config/              # 运行时配置（database.toml、ai.key、plugin-keys.json）
├── storage/             # 运行时数据（aula.sqlite、上传文件、install.lock）
└── Dockerfile           # 多阶段单二进制生产镜像
```

---

## 环境变量说明

| 环境变量 | 默认值 | 说明 |
| --- | --- | --- |
| `AULA_ADDR` | `:8080` | HTTP 监听地址 |
| `AULA_ROOT` | `.` | `config/` 与 `storage/` 根目录 |
| `AULA_RESTART_MODE` | *(进程内重启)* | Docker / Kubernetes / systemd 部署时设为 `supervisor`，由外部进程管理器拉起重启 |
| `AULA_FRONTEND_DIR` | *(内置前端)* | 自定义编译的 Lumi 前端目录（需含 `lumi-admin.js`、`lumi-admin.css` 及资源文件） |
| `AULA_FRONTEND_URL` | `/admin/lumi` | Lumi 前端访问前缀（支持设为 `https://` CDN 地址） |
| `AULA_AI_ENCRYPTION_KEY` | *(自动生成 `config/ai.key`)* | 显式指定 AI 模型密钥加密主密钥 |
| `AULA_PLUGIN_KEYS` | `config/plugin-keys.json` | 签名插件信任的 Ed25519 公钥环路径 |

---

## 日常开发工作流

### 1. 生成自己的业务模块

安装 `aula` CLI 并在 `app/` 下生成标准 Go 业务模块骨架：

```bash
go install github.com/duxweb/aula/cmd/aula@latest
aula gen module products
```

完整 10 分钟实战（Oro 建表 → `Typed*` 泛型接口 → 免编译 JSON 列表/表单页 → 菜单权限 → `aulatest`）见 [首个 CRUD 模块指南](https://duxweb.github.io/aula/zh-cn/guide/first-module/)。

### 2. 管理官方模块

```bash
aula module list                 # 查看已安装模块
aula module add <name>           # 从目录安装官方模块
aula module eject <name>         # 弹出模块源码到 app/ 深度定制
aula module remove <name>        # 移除模块
```

### 3. AI 辅助开发（官方 Skills）

一行命令把完整的 Aula 全栈规范（`aula`、`aula-ui`、`lumi`、`oro`、`runa`）装进 Claude Code / Cursor / Codex / Antigravity，让 AI 写 Go 模块与 Lumi JSON 页面不漂移、大幅省 Token：

```bash
npx skills add duxweb/aula
```

使用 CLI 校验任意 JSON 页面规格：

```bash
npx -y @duxweb/lumi-check app/products/pages/products.json --kind spec --json
```

### 4. 运行测试验证

```bash
GOWORK=off go test -race -count=1 ./...
```

---

## 前端定制与页面覆写

- **单页免编译覆写**：将修改后的 JSON 页面放到 `public/admin/assets/<模块名>/pages/<文件名>.json`，刷新即生效，无需重新编译 Go 二进制。
- **使用自编译 Lumi 前端**：使用相对路径（Vite `base: './'`）编译到 `web/dist/` 后启动：
  ```bash
  AULA_FRONTEND_DIR=web/dist AULA_FRONTEND_URL=/project-ui go run .
  ```
- **CDN 或内嵌单二进制**：仅设置 `AULA_FRONTEND_URL=https://cdn.example.com/lumi/` 可走 CDN；或在 `frontend.go` 中为 `FrontendConfig.Base` 传入自己的 `embed.FS` 打包进单二进制。

---

## 预装官方模块

| 模块 | 核心能力 |
| --- | --- |
| `system` | 管理员、RBAC 角色菜单、系统设置、存储上传、HMAC 对外接口授权与多域统计 |
| `install` | 首次启动可视化安装向导（数据库连接测试、迁移与超管初始化） |
| `ai` | 多模型接入、后台内嵌 AI Agent、MCP 工具目录与敏感操作审批流 |
| `knowledge` | 文档切片、向量化与语义检索（原生支持 `pgvector`、SQLite、MySQL） |
| `data` | 动态内容模型与自定义字段，无需重新编译即可扩展业务表 |
| `extensions` | Ed25519 签名校验的隔离进程 gRPC 插件管理与安全回滚 |

---

## 生产构建与 Docker 部署

### 单二进制编译

```bash
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o aula .
./aula
```

### Docker 部署

```bash
docker build -t my-aula-admin .
docker run -d --name aula-admin \
  --restart unless-stopped \
  -p 8080:8080 \
  -e AULA_RESTART_MODE=supervisor \
  -v $(pwd)/config:/app/config \
  -v $(pwd)/storage:/app/storage \
  -v $(pwd)/plugins:/app/plugins \
  my-aula-admin
```

> **生产注意事项：**
> - 务必持久化 `config/ai.key`（或通过 `AULA_AI_ENCRYPTION_KEY` 注入）与数据库，否则重启后无法解密已保存的 AI 密钥。
> - 源码模块同时支持 SQLite、MySQL 与 PostgreSQL；隔离进程 gRPC 插件需使用 MySQL 或 PostgreSQL。

---

## 相关文档

- [快速开始](https://duxweb.github.io/aula/zh-cn/guide/quick-start/) · [首个 CRUD 模块](https://duxweb.github.io/aula/zh-cn/guide/first-module/) · [安装与部署](https://duxweb.github.io/aula/zh-cn/guide/deployment/)
- [后台接口与 CRUD](https://duxweb.github.io/aula/zh-cn/backend/admin-api/) · [JSON 页面开发](https://duxweb.github.io/aula/zh-cn/ui/json-pages/) · [JS 扩展与前端包](https://duxweb.github.io/aula/zh-cn/ui/js-extensions/)
- [AI 辅助开发 (Skills)](https://duxweb.github.io/aula/zh-cn/advanced/ai-dev/) · [签名插件开发](https://duxweb.github.io/aula/zh-cn/advanced/plugins/) · [CLI 与测试验证](https://duxweb.github.io/aula/zh-cn/reference/cli-testing/) · [性能基准](https://duxweb.github.io/aula/zh-cn/performance/)
