<a id="readme-top"></a>

<div align="center">

[![CI][ci-shield]][ci-url]
[![Release][release-shield]][release-url]
[![Go Version][go-shield]][go-url]
[![Docker][docker-shield]][docker-url]
[![MIT License][license-shield]][license-url]

<br />

<a href="https://duxweb.github.io/aula/">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/duxweb/aula/main/assets/brand/logo-dark.svg" />
    <source media="(prefers-color-scheme: light)" srcset="https://raw.githubusercontent.com/duxweb/aula/main/assets/brand/logo-brand.svg" />
    <img src="https://raw.githubusercontent.com/duxweb/aula/main/assets/brand/logo-brand.svg" alt="Aula Starter" width="72" height="72" />
  </picture>
</a>

<h1 align="center">Aula Starter</h1>

<p align="center">
  Official starter template for <strong><a href="https://github.com/duxweb/aula">Aula</a></strong> — the <strong>AI-Driven Go Admin Framework</strong>.<br />
  Single-binary Go 1.27+ backend · Zero-build Lumi JSON UI · 6 Official Modules · Built-in AI Agent &amp; MCP
  <br /><br />
  <a href="https://duxweb.github.io/aula/"><strong>Explore the Docs »</strong></a>
  <br />
  <a href="https://duxweb.github.io/lumi/demo/">View Live Demo</a>
  &nbsp;·&nbsp;
  <a href="https://github.com/duxweb/aula-starter/issues/new?labels=bug">Report Bug</a>
  &nbsp;·&nbsp;
  <a href="https://github.com/duxweb/aula-starter/issues/new?labels=enhancement">Request Feature</a>
</p>

<p align="center">
  <strong>English</strong> &nbsp;|&nbsp; <a href="./README.zh-CN.md">简体中文</a>
</p>

</div>

<p align="center">
  <img src="https://raw.githubusercontent.com/duxweb/aula/main/assets/readme/preview-dashboard-en.png" alt="Aula Admin — Zero-Build Dark Dashboard in macOS Browser" width="100%" />
</p>

<details>
  <summary><strong>Table of Contents</strong></summary>
  <ol>
    <li><a href="#about-the-project">About The Project</a></li>
    <li><a href="#getting-started">Getting Started</a></li>
    <li><a href="#project-structure">Project Structure</a></li>
    <li><a href="#pre-installed-official-modules">Pre-Installed Official Modules</a></li>
    <li><a href="#daily-development-workflow">Daily Development Workflow</a></li>
    <li><a href="#configuration--customization">Configuration &amp; Customization</a></li>
    <li><a href="#production-deployment">Production Deployment</a></li>
    <li><a href="#contributing--license">Contributing &amp; License</a></li>
  </ol>
</details>

---

## About The Project

`aula-starter` gives you a production-ready Go admin application out of the box—no Node.js toolchain, no Vite/Webpack build step, and no UI boilerplate:

- **Single Binary Delivery**: Embeds the Lumi Admin React shell, module JSON specs, and i18n messages into one static Go binary.
- **Zero-Build JSON UI**: Author admin lists, filters, forms, drawers, and dashboards declaratively in JSON; extend with JS only when needed.
- **AI-Native Workflow**: Install official full-stack Skills (`npx skills add duxweb/aula`) so Claude Code, Cursor, Codex, or Antigravity generate compliant Go modules & Lumi pages with zero UI drift.
- **Ready for Production**: Visual `/install` setup wizard, RBAC & data scopes, HMAC public APIs, OpenAPI 3.1 docs with Basic Auth, unified `kit.Crypt()` key rotation, `Makefile`, and Docker Compose profiles for SQLite / MySQL 8 / PostgreSQL 16.

### Built With

[![Go][badge-go]][go-url]
[![Runa][badge-runa]][runa-url]
[![Oro][badge-oro]][oro-url]
[![Lumi][badge-lumi]][lumi-url]
[![Docker][badge-docker]][docker-url]
[![SQLite / MySQL / PostgreSQL][badge-db]][docs-deploy-url]

<p align="right">(<a href="#readme-top">back to top</a>)</p>

---

## Getting Started

### Prerequisites

- **Go 1.27+** (for local development — zero Node.js required)
- **Docker & Docker Compose** (optional, for containerized deployment or MySQL / PostgreSQL)

### Option 1: Run Locally in 30 Seconds

```bash
git clone https://github.com/duxweb/aula-starter.git
cd aula-starter
go run .            # or: make run
```

Open **`http://localhost:8080/install`** (or `/admin`, which redirects to `/install`) to finish the visual setup wizard:
1. Choose **SQLite** (default `storage/aula.sqlite`), **MySQL 8+**, or **PostgreSQL 15+**, and test the connection.
2. Create the initial super-administrator account.
3. Aula generates `config/app.toml` (`secret`) and `config/database.toml` (`0600`), runs migrations, writes `storage/install.lock`, and restarts into `/admin`. Once `storage/install.lock` exists, `/install` is permanently locked.

### Option 2: Docker Compose (SQLite / MySQL / PostgreSQL)

```bash
cp .env.example .env
docker compose up -d --build                      # Default: SQLite
# docker compose --profile mysql up -d --build    # With MySQL 8.4 (host: mysql)
# docker compose --profile postgres up -d --build # With PostgreSQL 16 (host: postgres)
```

Then open **`http://localhost:8080/install`** to initialize your database and admin account.

### Default Endpoints

| Endpoint | Purpose |
| :--- | :--- |
| `/` | Welcome page (override via `kit.Web().Get("/{$}", ...)` in your module) |
| `/install` | First-run visual setup wizard (active until `storage/install.lock` exists) |
| `/admin` | Embedded Lumi JSON Admin UI |
| `/api/admin/docs` | Interactive Admin OpenAPI 3.1 docs (Scalar UI) |
| `/api/admin/openapi.json` | Machine-readable Admin OpenAPI 3.1 schema |
| `/api/docs` | Public client API OpenAPI 3.1 docs (opt-in via `aula.APIOpenAPIConfig()` in `main.go`) |

<p align="right">(<a href="#readme-top">back to top</a>)</p>

---

## Project Structure

```text
aula-starter/
├── main.go              # Entrypoint wiring Runa providers (incl. crypt.Provider) & Aula
├── modules.gen.go       # Registered module list (managed by aula CLI)
├── aula.modules.json    # Installed official module manifest
├── frontend.go          # Lumi frontend base, default title & static asset configuration
├── frontend_title.go    # Rewrites the admin HTML shell title from saved site settings
├── favicon.go           # Serves public/favicon.ico & favicon.svg at the site root
├── Makefile             # Dev, test, vet, fmt, cross-compile release & DB container targets
├── Dockerfile           # Multi-stage single-binary production image
├── docker-compose.yml   # Compose stack with optional mysql / postgres profiles
├── .env.example         # Environment variable template for Docker Compose
├── app/                 # (On demand) Your custom Go modules via `aula gen module` / `eject`
├── config/              # Runtime config (app.toml, database.toml, optional openapi.toml)
├── public/              # Host-level static assets (favicon.*, admin/ext/index.js)
└── storage/             # Runtime data (aula.sqlite, uploads, install.lock)
```

<p align="right">(<a href="#readme-top">back to top</a>)</p>

---

## Pre-Installed Official Modules

| Module | Responsibility |
| :--- | :--- |
| **`system`** | Admins, RBAC roles, menus, settings, storage/uploads, HMAC API apps & multi-domain stats |
| **`install`** | First-run visual web wizard for DB setup, migrations & super-admin initialization |
| **`ai`** | Multi-provider LLM management, embedded admin AI Agent, MCP tools & approval flows |
| **`knowledge`** | Document ingestion, chunking & RAG vector search (`pgvector`, SQLite, MySQL) |
| **`data`** | Dynamic content models, forms & universal report builder without recompiling |
| **`extensions`** | Ed25519-signed out-of-process gRPC plugin manager with safe rollback |

<p align="right">(<a href="#readme-top">back to top</a>)</p>

---

## Daily Development Workflow

For local framework development, keep `aula`, `aula-modules`, `dux-orm` and `runa` next to this project. Copy `go.work.example` to `go.work` if no workspace exists. Verify `go env GOWORK` before running tests. The shared `aula.PluginConfigFromEnv(root)` reads the plugin settings. Before releasing check the pinned dependencies with `GOWORK=off go build -mod=readonly ./...`.

### 1. Scaffold & Manage Modules

```bash
go install github.com/duxweb/aula/cmd/aula@latest

aula gen module products         # Generate a compliant Go module under app/products
aula module list                 # List installed official modules
aula module add <name>           # Install a module from the catalog
aula module eject <name>         # Eject a module into app/ for full customization
aula module remove <name>        # Remove a module
```

> [!TIP]
> Follow the [First CRUD Module Guide](https://duxweb.github.io/aula/guide/first-module/) for a 10-minute end-to-end walkthrough (Oro model → `Typed*` CRUD API → JSON pages → RBAC & menus → `aulatest`).

### 2. AI-Assisted Development (Official Skills)

Equip Claude Code, Cursor, Codex, or Antigravity with the full Aula stack rules (`aula`, `aula-ui`, `lumi`, `oro`, `runa`) and verified API cheatsheets:

```bash
npx skills add duxweb/aula
```

Validate any JSON page spec before committing:

```bash
npx -y @duxweb/lumi-check app/products/pages/index.json --kind spec --json
```

### 3. Application Secret & Key Rotation (`crypt`)

```bash
go run . crypt:key --show        # Print a fresh 64-hex key for APP_SECRET
go run . crypt:key               # Write app.secret into config/app.toml if missing
go run . crypt:rotate --keep 3   # Rotate secret and retain the last 3 previous_secrets
```

### 4. Makefile Shortcuts

| Command | Action |
| :--- | :--- |
| `make run` | Run the application locally (`go run .`) |
| `make test` | Run `go vet ./...` and `go test -race -count=1 ./...` |
| `make fmt-check` | Verify Go formatting without modifying files |
| `make build` | Build a stripped static binary (`aula-starter`) |
| `make release` | Cross-compile binaries for macOS, Linux, and Windows into `dist/` |
| `make mysql` / `make postgres` | Start only the optional MySQL 8 or PostgreSQL 16 container |

<p align="right">(<a href="#readme-top">back to top</a>)</p>

---

## Configuration & Customization

<details>
<summary><strong>Environment Variables Reference</strong></summary>

| Variable | Default | Description |
| :--- | :--- | :--- |
| `AULA_ADDR` | `:8080` | HTTP listen address |
| `AULA_ROOT` | `.` | Root directory resolving `config/`, `storage/`, `public/`, `plugins/` |
| `AULA_DEV` | `false` | Set `true` in dev to bypass caches and hot-reload local module `pages/` & `locales/` |
| `AULA_RESTART_MODE` | *(in-process)* | Set `supervisor` in Docker / Kubernetes / systemd |
| `APP_SECRET` | *(auto `config/app.toml`)* | Root secret for `kit.Crypt()` encryption, signing & `DeriveKey("jwt")` |
| `AULA_FRONTEND_DIR` | *(embedded)* | Local directory of a custom Lumi build (`lumi-admin.js`, `lumi-admin.css`) |
| `AULA_FRONTEND_URL` | `/admin/lumi` | Base URL serving Lumi frontend (supports `https://` CDN when `AULA_FRONTEND_DIR` is unset) |
| `AULA_PLUGIN_KEYS` | `config/plugin-keys.json` | Trusted Ed25519 public key ring for signed gRPC plugins |
| `AULA_ALLOW_UNSIGNED_PLUGINS` | `false` | Dev-only toggle for unsigned gRPC plugins (requires `AULA_DEV=true`) |
| `AULA_MODULE_MARKET` | *(built-in catalog)* | Custom module/plugin catalog URL or local JSON path |

</details>

<details>
<summary><strong>OpenAPI Docs Protection (<code>config/openapi.toml</code>)</strong></summary>

Protect `/api/admin/docs` and `/api/admin/openapi.json` with single or multi-account HTTP Basic Auth (or disable docs in production):

```toml
[basic_auth]
realm = "Aula API Docs"

[[basic_auth.users]]
username = "dev"
password = "dev-password"

[[basic_auth.users]]
username = "qa"
password = "qa-password"

# Optional per-domain override
[admin.basic_auth.accounts]
ops = "ops-password"

# Or disable a docs domain
[api]
enabled = false
```

You can also place `[openapi.basic_auth]` directly inside `config/app.toml`.

</details>

<details>
<summary><strong>Frontend Customization &amp; Host-Side Page Overrides</strong></summary>

Every Aula module embeds its own `pages/`, `locales/`, `settings/`, and `ext/` via Go `embed.FS` (`kit.Assets(assets)`) — **`public/admin/` is never required** for normal development or module publishing. Set `AULA_DEV=true` locally to hot-reload module `pages/` and `locales/` from disk.

- **Host-level custom Lumi components (zero base rebuild, no Go edits)**: drop `public/admin/ext/index.js` (plain ESM JS or a pre-compiled ESM component bundle consuming `runtime` / `window.LumiAdmin.runtime`) + optional `public/admin/ext/index.css` to register custom `components`, `actions`, `handlers`, or `drawers` without editing `modules.gen.go` or rebuilding Lumi. Aula auto-discovers both files into `/admin/config.json` `modules` and the Admin HTML shell (or add extra URLs via `FrontendConfig.Modules` / `FrontendConfig.Styles` in `frontend.go`). The starter ships a host-level `public/admin/ext/index.js` that links the site favicon, adds the "Tabs follow menu" switch (off by default), and hides redundant module tooltips while module names are shown (Node unit tests: `node --test tests/*.test.mjs`). Replace or remove it for your own admin customization.
- **Default branding & favicon**: `frontend.go` uses `site_title` from `config/app.toml` for the default admin title (falling back to `name`, then `Aula`); once a site name is saved in settings, `frontend_title.go` uses it for the HTML shell. The binary embeds `public/favicon.ico` and `public/favicon.svg` and serves them at `/favicon.ico` and `/favicon.svg`. At startup, a matching file directly under `AULA_ROOT/public/` overrides the embedded icon for that format.
- **Optional host-side override**: tweak a single page from an installed module without editing its Go source by placing a file at `public/admin/assets/<module>/pages/<file>.json`.
- **Custom Lumi build**: build with Vite `base: './'` into `web/dist/` and run `AULA_FRONTEND_DIR=web/dist AULA_FRONTEND_URL=/project-ui go run .`.
- **CDN or custom embedded build**: set `AULA_FRONTEND_URL=https://cdn.example.com/lumi/`, or assign `FrontendConfig.Base` in `frontend.go` to your own `embed.FS`.

</details>

<p align="right">(<a href="#readme-top">back to top</a>)</p>

---

## Production Deployment

### Single Binary

```bash
make build          # or: CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o aula-starter .
./aula-starter
```

### Docker Compose

```bash
cp .env.example .env
# Edit .env: set strong passwords and optional APP_SECRET for multi-replica clusters
docker compose up -d --build
```

> [!IMPORTANT]
> - Persist `config/app.toml` (`secret`) — or inject `APP_SECRET` identically across replicas — along with your database. Rotate keys safely via `go run . crypt:rotate`.
> - All source modules support SQLite, MySQL, and PostgreSQL; out-of-process gRPC plugins require MySQL or PostgreSQL.

<p align="right">(<a href="#readme-top">back to top</a>)</p>

---

## Contributing & License

Contributions, issues, and feature requests are welcome! Feel free to open an [issue](https://github.com/duxweb/aula-starter/issues) or submit a pull request.

Distributed under the **MIT License**. See [`LICENSE`](./LICENSE) for details.

### Documentation & Ecosystem

- **Aula Docs**: [Quick Start](https://duxweb.github.io/aula/guide/quick-start/) · [First CRUD Module](https://duxweb.github.io/aula/guide/first-module/) · [Deployment](https://duxweb.github.io/aula/guide/deployment/) · [Admin API & CRUD](https://duxweb.github.io/aula/backend/admin-api/) · [JSON Pages](https://duxweb.github.io/aula/ui/json-pages/) · [AI-Assisted Dev](https://duxweb.github.io/aula/advanced/ai-dev/) · [CLI & Testing](https://duxweb.github.io/aula/reference/cli-testing/) · [Benchmarks](https://duxweb.github.io/aula/performance/)
- **Underlying Stack**: [Aula Core](https://github.com/duxweb/aula) · [Official Modules](https://github.com/duxweb/aula-modules) · [Runa Go Micro-Kernel](https://duxweb.github.io/runa/) · [Oro Generic ORM](https://duxweb.github.io/oro/) · [Lumi JSON UI](https://duxweb.github.io/lumi/) ([Live Demo](https://duxweb.github.io/lumi/demo/))

<p align="right">(<a href="#readme-top">back to top</a>)</p>

<!-- Markdown link & badge references -->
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
[badge-runa]: https://img.shields.io/badge/Runa-Microkernel-4f46e5?style=for-the-badge
[runa-url]: https://duxweb.github.io/runa/
[badge-oro]: https://img.shields.io/badge/Oro-Generic_ORM-0f766e?style=for-the-badge
[oro-url]: https://duxweb.github.io/oro/
[badge-lumi]: https://img.shields.io/badge/Lumi-JSON_UI-7c3aed?style=for-the-badge
[lumi-url]: https://duxweb.github.io/lumi/
[badge-docker]: https://img.shields.io/badge/Docker-Ready-2496ED?style=for-the-badge&logo=docker&logoColor=white
[badge-db]: https://img.shields.io/badge/SQLite_|_MySQL_|_PostgreSQL-334155?style=for-the-badge
[docs-deploy-url]: https://duxweb.github.io/aula/guide/deployment/

## Operational checks

Set a random `AULA_MONITOR_TOKEN` to enable Runa Observe. Keep `/_ops/` private. The unauthenticated `/_ops/health` checks liveness and `/_ops/ready` checks installation and the database. Send the bearer token when scraping `/_ops/metrics`. Leave debug off. CI runs the module schema twice against disposable SQLite, MySQL and PostgreSQL databases. From a sibling Aula checkout run `scripts/check-application.sh ../aula-starter` for a clean installation and recovery rehearsal. See Aula's RELEASE.md for migration and rollback.

### Isolated Linux test on Apple silicon

With the [Apple container CLI](https://github.com/apple/container) installed, start its service and run the release drill. The test guest runs as a non-root user with 2 CPUs, 768 MiB of memory and only loopback networking. Only the binary and test scripts are copied into a temporary read-only mount. The first run downloads a pinned Python Alpine image.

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

The drill checks installation, restarts, two schema syncs, login and logout, monitoring, graceful shutdown and snapshot recovery. It removes the guest. Run `container system stop` only when no other tasks depend on the service.
