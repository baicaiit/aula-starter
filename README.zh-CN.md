<a id="readme-top"></a>

<div align="center">

[![CI][ci-shield]][ci-url]
[![Release][release-shield]][release-url]
[![Go 版本][go-shield]][go-url]
[![Docker][docker-shield]][docker-url]
[![MIT License][license-shield]][license-url]

<br />

<a href="https://duxweb.github.io/aula/zh-cn/">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/duxweb/aula/main/assets/brand/logo-dark.svg" />
    <source media="(prefers-color-scheme: light)" srcset="https://raw.githubusercontent.com/duxweb/aula/main/assets/brand/logo-brand.svg" />
    <img src="https://raw.githubusercontent.com/duxweb/aula/main/assets/brand/logo-brand.svg" alt="Aula Starter" width="72" height="72" />
  </picture>
</a>

<h1 align="center">Aula Starter</h1>

<p align="center">
  <strong><a href="https://github.com/duxweb/aula">Aula</a></strong> 官方项目启动模板——<strong>AI 驱动的 Go 后台开发框架</strong><br />
  Go 1.27+ 单二进制交付 · 免编译 Lumi JSON 前端 · 6 大官方模块 · 原生 AI Agent 与 MCP
  <br /><br />
  <a href="https://duxweb.github.io/aula/zh-cn/"><strong>浏览中文文档 »</strong></a>
  <br />
  <a href="https://duxweb.github.io/lumi/demo/">在线演示</a>
  &nbsp;·&nbsp;
  <a href="https://github.com/duxweb/aula-starter/issues/new?labels=bug">反馈 Bug</a>
  &nbsp;·&nbsp;
  <a href="https://github.com/duxweb/aula-starter/issues/new?labels=enhancement">提交需求</a>
</p>

<p align="center">
  <a href="./README.md">English</a> &nbsp;|&nbsp; <strong>简体中文</strong>
</p>

</div>

<p align="center">
  <img src="https://raw.githubusercontent.com/duxweb/aula/main/assets/readme/preview-dashboard-zh.png" alt="Aula 管理后台 — 暗色零构建仪表盘浏览器预览" width="100%" />
</p>

<details>
  <summary><strong>目录导航</strong></summary>
  <ol>
    <li><a href="#项目简介">项目简介</a></li>
    <li><a href="#快速开始">快速开始</a></li>
    <li><a href="#目录结构">目录结构</a></li>
    <li><a href="#预装官方模块">预装官方模块</a></li>
    <li><a href="#日常开发工作流">日常开发工作流</a></li>
    <li><a href="#配置与定制">配置与定制</a></li>
    <li><a href="#生产部署">生产部署</a></li>
    <li><a href="#参与贡献与协议">参与贡献与协议</a></li>
  </ol>
</details>

---

## 项目简介

`aula-starter` 是开箱即用的生产级 Go 后台模板——**无需 Node.js、无需 Vite/Webpack 编译、无需手写重复后台样板**：

- **单二进制交付**：内置 Lumi Admin React 壳子、各模块 JSON 页面与多语言，编译成一个可执行文件即可上线。
- **JSON 免编译写页面**：用声明式 JSON 编排列表、筛选栏、表单、抽屉与仪表盘，复杂交互再按需下沉 JS。
- **AI 原生开发闭环**：一行命令安装全栈官方 Skills（`npx skills add duxweb/aula`），让 Claude Code / Cursor / Codex / Antigravity 按规范端到端生成 Go 模块与 Lumi 页面，UI 不漂移、大幅省 Token。
- **生产级基础设施**：内置可视化 `/install` 向导、RBAC 与数据范围、HMAC 对外接口授权、OpenAPI 3.1 文档（支持 Basic Auth）、统一 `kit.Crypt()` 密钥轮换、`Makefile` 以及支持 SQLite / MySQL 8 / PostgreSQL 16 的 Docker Compose。

### 核心技术栈

[![Go][badge-go]][go-url]
[![Runa][badge-runa]][runa-url]
[![Oro][badge-oro]][oro-url]
[![Lumi][badge-lumi]][lumi-url]
[![Docker][badge-docker]][docker-url]
[![SQLite / MySQL / PostgreSQL][badge-db]][docs-deploy-url]

<p align="right">(<a href="#readme-top">返回顶部</a>)</p>

---

## 快速开始

### 环境要求

- **Go 1.27+**（本地开发零 Node.js 依赖）
- **Docker & Docker Compose**（可选，用于容器化部署或拉起 MySQL / PostgreSQL）

### 方式一：30 秒本地启动

```bash
git clone https://github.com/duxweb/aula-starter.git
cd aula-starter
go run .            # 或：make run
```

浏览器打开 **`http://localhost:8080/install`**（访问 `/admin` 也会自动跳转至 `/install`）完成可视化安装向导：
1. 选择 **SQLite**（默认 `storage/aula.sqlite`）、**MySQL 8+** 或 **PostgreSQL 15+** 并测试连接。
2. 创建超级管理员账号。
3. 系统自动以 `0600` 权限生成 `config/app.toml`（含随机 `secret`）与 `config/database.toml`、执行建表迁移、写入 `storage/install.lock` 并重启进入 `/admin`。生成 `storage/install.lock` 后 `/install` 永久关闭。

### 方式二：Docker Compose（SQLite / MySQL / PostgreSQL）

```bash
cp .env.example .env
docker compose up -d --build                      # 默认：SQLite
# docker compose --profile mysql up -d --build    # 附带 MySQL 8.4（主机名：mysql）
# docker compose --profile postgres up -d --build # 附带 PostgreSQL 16（主机名：postgres）
```

随后访问 **`http://localhost:8080/install`** 完成初始化。

### 默认访问地址

| 路径 | 用途 |
| :--- | :--- |
| `/` | 默认欢迎页（可在业务模块中通过 `kit.Web().Get("/{$}", ...)` 接管首页） |
| `/install` | 首次可视化安装向导（生成 `storage/install.lock` 前生效） |
| `/admin` | Lumi JSON 管理后台（单二进制内嵌 React 前端） |
| `/api/admin/docs` | 管理端 OpenAPI 3.1 交互文档（Scalar UI） |
| `/api/admin/openapi.json` | 管理端 OpenAPI 3.1 原始 Schema |
| `/api/docs` | 对外客户端 API 的 OpenAPI 3.1 文档（在 `main.go` 传入 `aula.APIOpenAPIConfig()` 开启） |

<p align="right">(<a href="#readme-top">返回顶部</a>)</p>

---

## 目录结构

```text
aula-starter/
├── main.go              # 应用入口，装配 Runa 基础组件（含 crypt.Provider）与 Aula
├── modules.gen.go       # 模块注册清单（由 aula CLI 自动维护）
├── aula.modules.json    # 已安装的官方模块版本清单
├── frontend.go          # Lumi 前端基础包、默认标题与静态资源配置
├── frontend_title.go    # 按已保存的站点名称改写管理端 HTML 外壳标题
├── favicon.go           # 在站点根路径提供 public/favicon.ico 与 favicon.svg
├── Makefile             # 本地开发、测试、格式化、跨平台编译与数据库容器快捷命令
├── Dockerfile           # 多阶段单二进制生产镜像
├── docker-compose.yml   # 容器编排配置（支持 mysql / postgres 可选 profile）
├── .env.example         # Docker Compose 环境变量示例模板
├── app/                 # （按需生成）自定义 Go 业务模块目录，由 aula gen module / eject 创建
├── config/              # 运行时配置（app.toml、database.toml、可选 openapi.toml）
├── public/              # 宿主侧静态资源（favicon.*、admin/ext/index.js）
└── storage/             # 运行时数据（aula.sqlite、上传文件、install.lock）
```

<p align="right">(<a href="#readme-top">返回顶部</a>)</p>

---

## 预装官方模块

| 模块 | 核心能力 |
| :--- | :--- |
| **`system`** | 管理员、RBAC 角色菜单、系统设置、存储上传、HMAC 对外接口授权与多域统计 |
| **`install`** | 首次启动可视化安装向导（数据库连接测试、迁移与超管初始化） |
| **`ai`** | 多模型接入、后台内嵌 AI Agent、MCP 工具目录与敏感操作审批流 |
| **`knowledge`** | 文档切片、向量化与语义检索（原生支持 `pgvector`、SQLite、MySQL） |
| **`data`** | 动态内容模型、自定义表单与万能报表引擎，无需重新编译即可扩展业务 |
| **`extensions`** | Ed25519 签名校验的隔离进程 gRPC 插件管理与安全回滚 |

<p align="right">(<a href="#readme-top">返回顶部</a>)</p>

---

## 日常开发工作流

本地联调时将 `aula`、`aula-modules`、`dux-orm` 和 `runa` 放在本项目同级目录。首次配置可将 `go.work.example` 复制为 `go.work`，已有工作区时保留原配置并对照补充。用 `go env GOWORK` 确认生效。启动时通过 `aula.PluginConfigFromEnv(root)` 加载插件配置。发布前用 `GOWORK=off go build -mod=readonly ./...` 验证固定版本依赖。

### 1. 生成与管理模块

```bash
go install github.com/duxweb/aula/cmd/aula@latest

aula gen module products         # 在 app/products 下生成标准业务模块骨架
aula module list                 # 查看已安装官方模块
aula module add <name>           # 从目录安装官方模块
aula module eject <name>         # 弹出模块源码到 app/ 深度定制
aula module remove <name>        # 移除模块
```

> [!TIP]
> 完整 10 分钟实战（Oro 建表 → `Typed*` 泛型接口 → 免编译 JSON 列表/表单页 → 菜单权限 → `aulatest`）请阅读 [首个 CRUD 模块指南](https://duxweb.github.io/aula/zh-cn/guide/first-module/)。

### 2. AI 辅助开发（官方 Skills）

一行命令把完整的 Aula 全栈规范与 API 速查表（`aula`、`aula-ui`、`lumi`、`oro`、`runa`）装进 Claude Code / Cursor / Codex / Antigravity：

```bash
npx skills add duxweb/aula
```

提交前校验任意 JSON 页面规格：

```bash
npx -y @duxweb/lumi-check app/products/pages/index.json --kind spec --json
```

### 3. 应用密钥生成与轮换（`crypt`）

```bash
go run . crypt:key --show        # 生成并打印 64 位十六进制密钥（供 APP_SECRET 使用）
go run . crypt:key               # 若 config/app.toml 缺少 secret 则自动写入
go run . crypt:rotate --keep 3   # 安全轮换 secret 并自动保留最近 3 个 previous_secrets
```

### 4. Makefile 常用命令

| 命令 | 说明 |
| :--- | :--- |
| `make run` | 本地启动应用（`go run .`） |
| `make test` | 执行 `go vet ./...` 与 `go test -race -count=1 ./...` |
| `make fmt-check` | 检查 Go 代码格式（不改文件） |
| `make build` | 编译静态单二进制（`aula-starter`） |
| `make release` | 交叉编译 macOS / Linux / Windows 多平台产物到 `dist/` |
| `make mysql` / `make postgres` | 单独拉起本地 MySQL 8 或 PostgreSQL 16 容器 |

<p align="right">(<a href="#readme-top">返回顶部</a>)</p>

---

## 配置与定制

<details>
<summary><strong>完整环境变量说明</strong></summary>

| 环境变量 | 默认值 | 说明 |
| :--- | :--- | :--- |
| `AULA_ADDR` | `:8080` | HTTP 监听地址 |
| `AULA_ROOT` | `.` | 根目录，解析 `config/`、`storage/`、`public/`、`plugins/` |
| `AULA_DEV` | `false` | 本地开发设为 `true`，跳过缓存并热加载本地模块 `pages/` 与 `locales/` |
| `AULA_RESTART_MODE` | *(进程内重启)* | Docker / Kubernetes / systemd 部署时设为 `supervisor` |
| `APP_SECRET` | *(自动生成 `config/app.toml`)* | 通用应用密钥，供 `kit.Crypt()` 加解密、签名与 `DeriveKey("jwt")` 使用 |
| `AULA_FRONTEND_DIR` | *(内置前端)* | 自编译 Lumi 前端目录（含 `lumi-admin.js`、`lumi-admin.css`） |
| `AULA_FRONTEND_URL` | `/admin/lumi` | Lumi 前端访问前缀（未设 `AULA_FRONTEND_DIR` 时支持 `https://` CDN） |
| `AULA_PLUGIN_KEYS` | `config/plugin-keys.json` | 签名插件信任的 Ed25519 公钥环路径 |
| `AULA_ALLOW_UNSIGNED_PLUGINS` | `false` | 仅限本地开发允许加载未签名 gRPC 插件（需同时设置 `AULA_DEV=true`） |
| `AULA_MODULE_MARKET` | *(内置目录)* | 自定义模块/插件市场目录 URL 或本地 JSON 路径 |

</details>

<details>
<summary><strong>OpenAPI 文档鉴权（<code>config/openapi.toml</code>）</strong></summary>

新增 `config/openapi.toml` 即可零代码为 `/api/admin/docs` 与 `/api/admin/openapi.json` 开启单组或多组 HTTP Basic Auth，或在生产环境关闭文档：

```toml
[basic_auth]
realm = "Aula API Docs"

[[basic_auth.users]]
username = "dev"
password = "dev-password"

[[basic_auth.users]]
username = "qa"
password = "qa-password"

# 按域覆盖 /api/admin/docs
[admin.basic_auth.accounts]
ops = "ops-password"

# 或关闭某个文档域
[api]
enabled = false
```

也可以直接把 `[openapi.basic_auth]` 写进 `config/app.toml`。

</details>

<details>
<summary><strong>前端定制与宿主侧页面热覆盖</strong></summary>

每个 Aula 模块都通过 Go `embed.FS`（`kit.Assets(assets)`）把自身的 `pages/`、`locales/`、`settings/`、`ext/` 打包在模块内部——**正常开发和发布模块完全不需要 `public/admin/` 目录**。本地开发设置 `AULA_DEV=true` 即可免重启热加载磁盘上的页面与多语言。

- **宿主侧扩展自定义 Lumi 组件（免重编译基座、免改 Go 代码）**：直接将 `public/admin/ext/index.js`（原生 ESM JS，或复用 `runtime` / `window.LumiAdmin.runtime` 预编译的组件 ESM 产物）与可选 `public/admin/ext/index.css` 放入项目根目录，无需修改 `modules.gen.go` 或重编译 Lumi 基座即可注册自定义 `components`、`actions`、`handlers`、`drawers`。Aula 会自动注入 `/admin/config.json` 的 `modules` 与管理端 HTML 样式表（也可在 `frontend.go` 中通过 `FrontendConfig.Modules` / `FrontendConfig.Styles` 追加额外 URL）。模板自带宿主扩展 `public/admin/ext/index.js`，提供站点 favicon 链接、“标签跟随菜单”开关（默认关闭），并在开启“显示功能名称”时隐藏重复的模块悬浮提示（Node 单元测试：`node --test tests/*.test.mjs`）；可按需替换或删除。
- **默认品牌与 favicon**：`frontend.go` 默认读取 `config/app.toml` 的 `site_title` 作为管理端标题（缺失时回退 `name`，再回退 `Aula`）；在设置中保存站点名称后，`frontend_title.go` 用其改写 HTML 外壳标题。编译时将 `public/favicon.ico` 和 `public/favicon.svg` 嵌入可执行文件，通过 `/favicon.ico` 与 `/favicon.svg` 提供。启动时优先读取 `AULA_ROOT/public/` 根目录下的同名文件，缺少的格式使用内嵌图标。
- **可选宿主侧单页覆写**：不想修改第三方/官方模块源码、只想微调某 1 个页面时，可在 `public/admin/assets/<模块名>/pages/<文件名>.json` 放同名文件覆盖。
- **自编译 Lumi 前端**：使用 Vite `base: './'` 编译到 `web/dist/` 后运行 `AULA_FRONTEND_DIR=web/dist AULA_FRONTEND_URL=/project-ui go run .`。
- **CDN 或内嵌单二进制**：设置 `AULA_FRONTEND_URL=https://cdn.example.com/lumi/`，或在 `frontend.go` 中为 `FrontendConfig.Base` 传入自定义 `embed.FS`。

</details>

<p align="right">(<a href="#readme-top">返回顶部</a>)</p>

---

## 生产部署

### 单二进制编译

```bash
make build          # 或：CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o aula-starter .
./aula-starter
```

### Docker Compose

```bash
cp .env.example .env
# 编辑 .env：配置强密码，多副本集群统一注入 APP_SECRET
docker compose up -d --build
```

> [!IMPORTANT]
> - 务必持久化 `config/app.toml` 中的 `secret`（或在多副本间统一注入 `APP_SECRET`）与数据库；轮换密钥请运行 `go run . crypt:rotate`。
> - 源码模块同时支持 SQLite、MySQL 与 PostgreSQL；隔离进程 gRPC 插件需使用 MySQL 或 PostgreSQL。

<p align="right">(<a href="#readme-top">返回顶部</a>)</p>

---

## 参与贡献与协议

欢迎提交 [Issue](https://github.com/duxweb/aula-starter/issues) 反馈问题或发起 Pull Request 共同完善项目。

本项目基于 **MIT License** 开源，详见 [`LICENSE`](./LICENSE)。

### 文档与生态

- **Aula 开发文档**：[快速开始](https://duxweb.github.io/aula/zh-cn/guide/quick-start/) · [首个 CRUD 模块](https://duxweb.github.io/aula/zh-cn/guide/first-module/) · [安装与部署](https://duxweb.github.io/aula/zh-cn/guide/deployment/) · [后台接口与 CRUD](https://duxweb.github.io/aula/zh-cn/backend/admin-api/) · [JSON 页面开发](https://duxweb.github.io/aula/zh-cn/ui/json-pages/) · [AI 辅助开发](https://duxweb.github.io/aula/zh-cn/advanced/ai-dev/) · [CLI 与测试验证](https://duxweb.github.io/aula/zh-cn/reference/cli-testing/) · [性能基准](https://duxweb.github.io/aula/zh-cn/performance/)
- **底层与关联仓库**：[Aula 核心仓库](https://github.com/duxweb/aula) · [官方模块仓库](https://github.com/duxweb/aula-modules) · [Runa Go 微内核](https://duxweb.github.io/runa/zh-cn/) · [Oro 泛型 ORM](https://duxweb.github.io/oro/zh-cn/) · [Lumi JSON 前端](https://duxweb.github.io/lumi/)（[在线演示](https://duxweb.github.io/lumi/demo/)）

<p align="right">(<a href="#readme-top">返回顶部</a>)</p>

<!-- 徽章与链接定义 -->
[ci-shield]: https://img.shields.io/github/actions/workflow/status/duxweb/aula-starter/ci.yml?branch=main&style=flat-square&logo=githubactions&logoColor=white&label=CI
[ci-url]: https://github.com/duxweb/aula-starter/actions/workflows/ci.yml
[release-shield]: https://img.shields.io/github/v/release/duxweb/aula-starter?style=flat-square&color=4f46e5
[release-url]: https://github.com/duxweb/aula-starter/releases
[go-shield]: https://img.shields.io/badge/Go-1.27+-00ADD8?style=flat-square&logo=go&logoColor=white
[go-url]: https://go.dev/
[docker-shield]: https://img.shields.io/badge/Docker-Compose-2496ED?style=flat-square&logo=docker&logoColor=white
[docker-url]: ./docker-compose.yml
[license-shield]: https://img.shields.io/badge/License-MIT-111827?style=flat-square
[license-url]: ./LICENSE

[badge-go]: https://img.shields.io/badge/Go_1.27+-00ADD8?style=for-the-badge&logo=go&logoColor=white
[badge-runa]: https://img.shields.io/badge/Runa-微内核-4f46e5?style=for-the-badge
[runa-url]: https://duxweb.github.io/runa/zh-cn/
[badge-oro]: https://img.shields.io/badge/Oro-泛型_ORM-0f766e?style=for-the-badge
[oro-url]: https://duxweb.github.io/oro/zh-cn/
[badge-lumi]: https://img.shields.io/badge/Lumi-JSON_前端-7c3aed?style=for-the-badge
[lumi-url]: https://duxweb.github.io/lumi/
[badge-docker]: https://img.shields.io/badge/Docker-开箱部署-2496ED?style=for-the-badge&logo=docker&logoColor=white
[badge-db]: https://img.shields.io/badge/SQLite_|_MySQL_|_PostgreSQL-334155?style=for-the-badge
[docs-deploy-url]: https://duxweb.github.io/aula/zh-cn/guide/deployment/

## 运行检查

通过随机密钥 `AULA_MONITOR_TOKEN` 启用 Runa Observe，并将 `/_ops/` 限制在运维网络。存活检查 `/_ops/health` 和安装、数据库就绪检查 `/_ops/ready` 无需认证。采集 `/_ops/metrics` 时必须使用 Bearer 凭据。生产环境关闭调试。CI 在临时 SQLite、MySQL 和 PostgreSQL 上重复执行结构同步。在同级 Aula 仓库运行 `scripts/check-application.sh ../aula-starter` 可演练首次安装及备份恢复。升级、回退流程见 Aula 的 RELEASE.md。

### 在 Apple 芯片的 Mac 上验证 Linux 交付包

安装 [Apple container 命令行工具](https://github.com/apple/container) 后启动服务，执行下列验收命令。测试容器以普通用户运行，限制为 2 核、768 MiB 内存和环回网络。只读挂载的临时目录只含二进制和测试脚本。首次运行需要下载固定版本的 Python Alpine 镜像。

```sh
container system start
(
  set -eu
  export GOWORK=off
  tmp=$(mktemp -d)
  trap 'rm -rf "$tmp"' EXIT
  CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -mod=readonly -trimpath -o "$tmp/aula" .
  scripts="$(go list -m -f '{{.Dir}}' github.com/duxweb/aula)/scripts"
  python3 -B "$scripts/smoke-release.py" "$tmp/aula" --apple-container
)
```

脚本会检查安装、重启、两次迁移、登录和退出、监控鉴权、正常关停与备份恢复，然后自动删除容器。仅在确定没有其他任务依赖该服务时执行 `container system stop`。
