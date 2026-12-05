# Aula Starter 核心复核

2026 年 12 月 5 日，以 `fe73ce8` 为基线。`aula-starter` 是最小化可运行应用骨架，核心职责为读取环境变量、装配 `runa` Provider 与 `aula` 模块并启动服务。非测试 Go 源文件 214 行，改动后 226 行（净增 12 行，均为环境变量归一化与密钥 ID 严格校验）。

## 边界条件与加固

- **`plugins.go` 环境变量与公钥校验**：
  - 增加 `envBool`（支持 `1`/`true`/`yes`/`on` 大小写及首尾空白归一化），避免 `AULA_ALLOW_UNSIGNED_PLUGINS=TRUE` 或带空格时静默失效；
  - 忽略纯空白的 `plugin-keys.json`，去除公钥值首尾换行/空格，同时拒绝包含首尾空白字符的密钥 ID（防止密钥 ID 伪装或配置笔误）；
  - 新增 `plugins_test.go` 覆盖默认缺失文件、显式缺失路径、合法/非法密钥 ID 及 `AULA_ALLOW_UNSIGNED_PLUGINS` + `AULA_DEV` 组合门禁。
- **架构定位**：
  - 业务能力、缓存、安全校验与前端打包全部下沉在 `dux-orm`、`runa`、`aula`、`aula-modules`、`dux-js` 五个上游仓库；`aula-starter` 保持最薄装配层，避免在模板仓库中复制框架逻辑。

## 验证范围

- 本仓库：`go test -race -count=1 ./...` 与 `go vet ./...`；
- 全链路集成：在 `aula-starter` 工作区运行 `go test -race -count=1 github.com/duxweb/aula-modules/...`，并重新编译启动 `./.aula/aula-starter` 验证 `GET /admin/` 返回 `HTTP 200`。
