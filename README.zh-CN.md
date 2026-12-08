# Aula Starter

Aula Starter 集成 Aula core 及 system、install、ai、knowledge、data、extensions 官方模块。

> 发布状态：`go.mod` 引用的 Aula、官方模块和 Runa AI tool 版本目前无法从公开 Go proxy 下载。发布这些依赖前，外部开发者无法通过干净克隆直接运行。跨仓库本地开发请参考 [Aula 开发说明](https://github.com/duxweb/aula/blob/main/docs/development.md)。

## 运行

需要 Go 1.27 或更新版本：

```sh
go run .
```

打开 `http://localhost:8080/admin`。安装器会先测试并保存数据库连接。保存配置及创建管理员后，core 会自动重启，页面自动进入下一步。容器部署设置 `AULA_RESTART_MODE=supervisor`，由编排器重新拉起进程。

`AULA_ROOT` 指定 `config/` 和 `storage/` 的目录（默认当前目录）；`AULA_ADDR` 设置 HTTP 监听地址（默认 `:8080`）。

默认 SQLite 数据库保存在 `storage/aula.sqlite`。也可以使用 MySQL 或 PostgreSQL。数据库凭据会以仅文件所有者可读写的权限写入 `config/database.toml`。

## API 文档

Admin API 的 Runa 路由名同时作为权限标识。OpenAPI 3.1 文档位于 `http://localhost:8080/api/admin/openapi.json`，Scalar UI 位于 `http://localhost:8080/api/admin/docs`。

## 自定义前端基座

Aula 默认内嵌 Lumi Admin 基座。项目可以自行编译前端，将产物放在自己的 starter 目录，例如 `web/dist/`：

```sh
AULA_FRONTEND_DIR=web/dist AULA_FRONTEND_URL=/project-ui go run .
```

`AULA_FRONTEND_DIR` 支持绝对路径；相对路径按 `AULA_ROOT` 解析。构建目录须包含 `lumi-admin.js`、`lumi-admin.css` 和所有生成的分包与资源。编译时使用相对资源地址（Vite 的 `base: './'`）。`AULA_FRONTEND_URL` 决定资源的访问前缀，默认 `/admin/lumi`。构建目录配置错误时，服务启动会报错。

使用 CDN 时，只设置绝对 HTTP(S) 地址的 `AULA_FRONTEND_URL`；需要单二进制部署时，将项目自己的嵌入文件系统传给 `FrontendConfig.Base`。示例见[前端构建说明](https://github.com/duxweb/aula/blob/main/docs/frontend.md)。

`public/admin/` 的文件映射到 `/admin/`；在 `public/admin/assets/<module>/pages/<file>.json` 可覆盖模块页面。默认只忽略生成的 `web/dist/`，前端源码和 public 覆盖文件可以随项目提交。

## 扩展

在 `app/` 下添加 Go 模块，实现 `aula.Module` 并在 `main.go` 注册。菜单别名与已注册路由名相同时使用该路由权限。目录菜单支持任意层级嵌套；页面地址是独立于 API 地址的前端路由。

## AI 与插件

AI 凭据使用自动生成的 `config/ai.key` 加密，也可配置 `AULA_AI_ENCRYPTION_KEY`；请持久化密钥及数据库。插件默认要求签名，信任公钥放在 `config/plugin-keys.json`，或用 `AULA_PLUGIN_KEYS` 指定。进程插件需要 MySQL/PostgreSQL；SQLite 可运行全部源码模块。模块生成、安装与接管由独立 `aula` CLI 完成。参见 [模块说明](https://github.com/duxweb/aula/blob/main/docs/modules.md)、[AI 说明](https://github.com/duxweb/aula/blob/main/docs/ai.md)和[插件说明](https://github.com/duxweb/aula/blob/main/docs/plugins.md)。如需为 AI 编程助手一键安装完整的 Aula Skills 链路（`aula`、`aula-ui`、`lumi`、`oro`、`runa`），运行 `npx skills add duxweb/aula`。

## 存储与上传方式

“系统 → 存储配置”支持多条 local/S3 配置；“系统 → 上传设置”可选择默认存储、后台上传或直传，以及文件限制。存储密钥按原文保存并向有存储管理权限的管理员回显。两种方式均接入 Lumi 的标准上传票据流程。参见[存储说明](https://github.com/duxweb/aula/blob/main/docs/storage.md)。

## 默认首页

站点根路径 `/` 默认提供欢迎页，包含后台与 API 文档入口。源码 CMS 模块可以通过 `kit.Web().Get("/{$}", handler)` 接管首页，或注册整站路由。未匹配的地址保留正常 404；API 错误按 `Accept` 协商格式，默认 JSON，明确返回 JSON 的成功接口继续返回 JSON。参见[HTTP 说明](https://github.com/duxweb/aula/blob/main/docs/http.md)。
