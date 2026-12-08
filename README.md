# Aula Starter

Official starter template for **[Aula](https://github.com/duxweb/aula)** — the **AI-Driven Go Admin Framework** built on Runa, Oro generic ORM, and zero-build Lumi JSON UI.

<p align="center">
  <a href="https://duxweb.github.io/aula/">Docs</a> ·
  <a href="https://duxweb.github.io/aula/zh-cn/">中文文档</a> ·
  <a href="https://duxweb.github.io/lumi/demo/">Live Demo</a> ·
  <a href="https://github.com/duxweb/aula">Aula Core</a> ·
  <a href="https://github.com/duxweb/aula-modules">Official Modules</a>
</p>

<p align="center">
  <strong>English</strong> | <a href="./README.zh-CN.md">简体中文</a>
</p>

<p align="center">
  <a href="https://github.com/duxweb/aula-starter/actions/workflows/ci.yml"><img alt="CI" src="https://github.com/duxweb/aula-starter/actions/workflows/ci.yml/badge.svg"></a>
  <img alt="Go" src="https://img.shields.io/badge/go-1.27+-00ADD8.svg">
  <img alt="License" src="https://img.shields.io/badge/license-MIT-black.svg">
</p>

---

## Quick Start

Requires **Go 1.27+**. Zero Node.js or frontend build toolchain needed.

```bash
git clone https://github.com/duxweb/aula-starter.git
cd aula-starter
AULA_INSTALL_TOKEN="$(openssl rand -hex 32)" go run .
```

> Copy the generated `AULA_INSTALL_TOKEN` (or export your own token first). The first-run setup wizard requires it to authenticate database & admin creation; once `storage/install.lock` is written, you can remove `AULA_INSTALL_TOKEN` and start with plain `go run .`.

Open `http://localhost:8080/install` (or `/admin`, which redirects to `/install`) to run the visual setup wizard:
1. Enter your `AULA_INSTALL_TOKEN`, choose **SQLite** (default `storage/aula.sqlite`), **MySQL 8+**, or **PostgreSQL 15+**, and test the connection.
2. Create the initial super-administrator account.
3. Aula writes `config/database.toml` (owner-only permissions), runs migrations, writes `storage/install.lock`, and restarts automatically into `/admin`.

### Default Endpoints

| Endpoint | Purpose |
| --- | --- |
| `/` | Welcome page (override via `kit.Web().Get("/{$}", ...)` in a custom module) |
| `/install` | First-run visual setup wizard (active until `storage/install.lock` exists) |
| `/admin` | Lumi JSON Admin UI (embedded single-binary React frontend) |
| `/api/admin/docs` | Interactive OpenAPI 3.1 docs (Scalar UI) for Admin APIs |
| `/api/admin/openapi.json` | Machine-readable Admin OpenAPI 3.1 schema |
| `/api/docs` | Public client API OpenAPI 3.1 docs (opt-in: pass `aula.APIOpenAPIConfig()` to `openapi.Provider` in `main.go`) |

---

## Project Structure

```text
aula-starter/
├── main.go              # Application entrypoint wiring Runa providers & Aula
├── modules.gen.go       # Registered module list (managed by aula CLI)
├── aula.modules.json    # Installed official module manifest
├── frontend.go          # Lumi frontend base & static asset configuration
├── plugins.go           # Signed out-of-process gRPC plugin configuration
├── app/                 # (Created on demand) Your custom Go modules via aula gen module / eject
├── public/admin/        # (Optional, absent by default) Host-side override only — modules embed pages/ & locales/ via embed.FS
├── config/              # Runtime config (database.toml, ai.key, optional plugin-keys.json)
├── storage/             # Runtime data (aula.sqlite, uploads, install.lock)
└── Dockerfile           # Multi-stage single-binary production image
```

---

## Environment Variables

| Variable | Default | Description |
| --- | --- | --- |
| `AULA_INSTALL_TOKEN` | *(required on first run)* | Setup token required by `/install` until `storage/install.lock` is written |
| `AULA_ADDR` | `:8080` | HTTP listen address |
| `AULA_ROOT` | `.` | Root directory resolving `config/`, `storage/`, `public/`, `plugins/`, and relative `AULA_FRONTEND_DIR` / `AULA_PLUGIN_KEYS` |
| `AULA_DEV` | `false` | Set `true` in local dev to bypass asset/locale caches, reload local module `pages/` from disk, or allow unsigned dev plugins |
| `AULA_RESTART_MODE` | *(in-process)* | Set to `supervisor` in Docker / Kubernetes / systemd so restarts delegate to the container supervisor |
| `AULA_FRONTEND_DIR` | *(embedded)* | Local directory of a custom Lumi build (`lumi-admin.js`, `lumi-admin.css`, assets) |
| `AULA_FRONTEND_URL` | `/admin/lumi` | Base URL serving the Lumi frontend (use an `https://` CDN URL only when `AULA_FRONTEND_DIR` is unset) |
| `AULA_AI_ENCRYPTION_KEY` | *(auto `config/ai.key`)* | Explicit encryption key for AI provider credentials |
| `AULA_PLUGIN_KEYS` | `config/plugin-keys.json` | Trusted Ed25519 public key ring for signed gRPC plugins |
| `AULA_ALLOW_UNSIGNED_PLUGINS` | `false` | Dev-only toggle for unsigned gRPC plugins (requires `AULA_DEV=true`) |
| `AULA_MODULE_MARKET` | *(built-in catalog)* | Custom module/plugin catalog URL or local JSON path |

---

## Daily Development Workflow

### 1. Scaffold Your Own Business Module

Install the `aula` CLI and generate a self-contained Go module under `app/`:

```bash
go install github.com/duxweb/aula/cmd/aula@latest
aula gen module products
```

See the [First CRUD Module Guide](https://duxweb.github.io/aula/guide/first-module/) for a complete 10-minute walkthrough (Oro model → `Typed*` CRUD API → zero-build JSON pages → RBAC & menus → `aulatest`).

### 2. Manage Official Modules

```bash
aula module list                 # List installed modules
aula module add <name>           # Install a module from the catalog
aula module eject <name>         # Eject a module into app/ for full customization
aula module remove <name>        # Remove a module
```

### 3. AI-Assisted Development (Official Skills)

Equip Claude Code, Cursor, Codex, or Antigravity with the full Aula stack rules (`aula`, `aula-ui`, `lumi`, `oro`, `runa`) so AI generates Go modules and Lumi JSON pages without UI drift and with minimal tokens:

```bash
npx skills add duxweb/aula
```

Validate any JSON page spec before running:

```bash
npx -y @duxweb/lumi-check app/products/pages/statuses.json --kind spec --json
```

### 4. Test & Verify

```bash
GOWORK=off go test -race -count=1 ./...
```

---

## Frontend Customization & Page Overrides

Every Aula module embeds its own `pages/`, `locales/`, `settings/`, and `ext/` directly via Go `embed.FS` (`kit.Assets(assets)`) — **`public/admin/` is never required** for normal development or module publishing. During local development, set `AULA_DEV=true` to reload local module `pages/` and `locales/` from disk without rebuilding.

- **Optional host-side page override**: if you want to tweak a single page from an installed third-party/official module without editing its Go source, place an override at `public/admin/assets/<module>/pages/<file>.json`.
- **Use a custom Lumi frontend build**: compile with relative paths (`base: './'` in Vite) into `web/dist/` and start with:
  ```bash
  AULA_FRONTEND_DIR=web/dist AULA_FRONTEND_URL=/project-ui go run .
  ```
- **CDN or embedded custom build**: set `AULA_FRONTEND_URL=https://cdn.example.com/lumi/` for CDN delivery, or assign `FrontendConfig.Base` in `frontend.go` to your own `embed.FS` for single-binary shipping.

---

## Pre-Installed Official Modules

| Module | Responsibility |
| --- | --- |
| `system` | Admins, RBAC roles, menus, settings, storage/uploads, HMAC API apps & multi-domain stats |
| `install` | First-run visual web wizard for DB setup, migrations & admin initialization |
| `ai` | Multi-provider LLM management, embedded admin AI Agent, MCP tools & approval flows |
| `knowledge` | Document ingestion, chunking & RAG vector search (`pgvector`, SQLite, MySQL) |
| `data` | Dynamic content models and custom schemas without recompiling |
| `extensions` | Ed25519-signed out-of-process gRPC plugin manager with safe rollback |

---

## OpenAPI Docs Protection (`config/openapi.toml`)

By default, `/api/admin/docs` and `/api/admin/openapi.json` are readable without authentication (calling any `/api/admin/*` endpoint still enforces admin RBAC). Create `config/openapi.toml` to enable single-account or multi-account HTTP Basic Auth (or disable docs completely in production):

```toml
[basic_auth]
realm = "Aula API Docs"

[[basic_auth.users]]
username = "dev"
password = "dev-password"

[[basic_auth.users]]
username = "qa"
password = "qa-password"

# Optional per-domain override for /api/admin/docs
[admin.basic_auth.accounts]
ops = "ops-password"

# Or disable a docs domain completely
[api]
enabled = false
```

You can also place `[openapi.basic_auth]` directly in `config/app.toml`.

---

## Production & Docker Deployment

### Single Binary

```bash
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o aula .
./aula
```

### Docker

```bash
docker build -t my-aula-admin .
docker run -d --name aula-admin \
  --restart unless-stopped \
  -p 8080:8080 \
  -e AULA_RESTART_MODE=supervisor \
  -e AULA_INSTALL_TOKEN="$(openssl rand -hex 32)" \
  -v $(pwd)/config:/app/config \
  -v $(pwd)/storage:/app/storage \
  -v $(pwd)/plugins:/app/plugins \
  my-aula-admin
```

> **Production notes:**
> - Remove `AULA_INSTALL_TOKEN` after completing the `/install` wizard (`storage/install.lock` created).
> - Persist both `config/ai.key` (or `AULA_AI_ENCRYPTION_KEY`) and your database so encrypted AI credentials remain decryptable across restarts.
> - All source modules run on SQLite, MySQL, or PostgreSQL; out-of-process gRPC plugins require MySQL or PostgreSQL.

---

## Documentation & Ecosystem

- **Aula Docs**: [Quick Start](https://duxweb.github.io/aula/guide/quick-start/) · [First CRUD Module](https://duxweb.github.io/aula/guide/first-module/) · [Install & Deploy](https://duxweb.github.io/aula/guide/deployment/) · [Admin API & CRUD](https://duxweb.github.io/aula/backend/admin-api/) · [JSON Pages](https://duxweb.github.io/aula/ui/json-pages/) · [AI-Assisted Dev](https://duxweb.github.io/aula/advanced/ai-dev/) · [CLI & Testing](https://duxweb.github.io/aula/reference/cli-testing/) · [Benchmarks](https://duxweb.github.io/aula/performance/)
- **Underlying Stack**: [Runa Go Micro-Kernel](https://duxweb.github.io/runa/) · [Oro Generic ORM](https://duxweb.github.io/oro/) · [Lumi JSON UI](https://duxweb.github.io/lumi/) ([Live Demo](https://duxweb.github.io/lumi/demo/))
