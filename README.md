# Aula Starter

Aula Starter combines Aula core with the system, install, ai, knowledge, data, and extensions official modules.

> Release status: the versioned Aula, official module, and Runa AI tool dependencies in `go.mod` are not yet available from the public Go proxy. A public clean checkout cannot run until those releases are published. For local cross-repository development, see the [Aula development guide](https://github.com/duxweb/aula/blob/main/docs/development.md).

## Run

Use Go 1.27 or newer:

```sh
go run .
```

Open `http://localhost:8080/admin`. The installer tests and saves the database connection. Core restarts automatically after configuration and administrator creation, and the page advances to the next step. Containers use `AULA_RESTART_MODE=supervisor` with an orchestration restart policy.

`AULA_ROOT` selects the directory for `config/` and `storage/` (default: the current directory). `AULA_ADDR` sets the HTTP listen address (default: `:8080`).

The initial SQLite connection is stored at `storage/aula.sqlite`. The installer also accepts MySQL and PostgreSQL connection strings. Database credentials are written to `config/database.toml` with owner-only file permissions.

## API documentation

The Admin API uses named Runa routes as permission identifiers. Its OpenAPI 3.1 document is available at `http://localhost:8080/api/admin/openapi.json`, with the Scalar UI at `http://localhost:8080/api/admin/docs`.

## Custom frontend build

The default Lumi Admin base is embedded in Aula. To use your own compiled base, keep its files in your starter project, for example `web/dist/`, and run:

```sh
AULA_FRONTEND_DIR=web/dist AULA_FRONTEND_URL=/project-ui go run .
```

`AULA_FRONTEND_DIR` may be absolute or relative to `AULA_ROOT`. The output must contain `lumi-admin.js`, `lumi-admin.css`, and all generated chunks and assets. Compile with relative asset URLs (`base: './'` in Vite). Aula serves the entire build at `AULA_FRONTEND_URL`, which defaults to `/admin/lumi`. Invalid build paths fail at startup.

For a CDN, set only `AULA_FRONTEND_URL` to an absolute HTTP(S) URL. For a single-binary project build, set `FrontendConfig.Base` to your own embedded filesystem instead. See the [frontend build guide](https://github.com/duxweb/aula/blob/main/docs/frontend.md) for examples.

Files under `public/admin/` are served under `/admin/`. Override a module page at `public/admin/assets/<module>/pages/<file>.json`. The generated `web/dist/` directory is ignored; frontend source and public overrides can be committed with your project.

## Extend

Add a Go module under `app/`, implement `aula.Module`, and register it in `main.go`. A menu alias that matches a registered route name uses that route's permission. Menu directories can be nested to any depth; page paths remain frontend URLs and are independent of API paths.

## AI and plugins

AI credentials use the generated `config/ai.key`, or an explicit `AULA_AI_ENCRYPTION_KEY`. Persist the key and database. Plugins require trusted signatures; put public keys in `config/plugin-keys.json` or select a file with `AULA_PLUGIN_KEYS`. Process plugins require MySQL/PostgreSQL; SQLite runs all source modules. The standalone `aula` CLI generates, installs, removes and ejects source modules. See the [module guide](https://github.com/duxweb/aula/blob/main/docs/modules.md), [AI guide](https://github.com/duxweb/aula/blob/main/docs/ai.md) and [plugin guide](https://github.com/duxweb/aula/blob/main/docs/plugins.md). Install the full Aula AI coding skills chain (`aula`, `aula-ui`, `lumi`, `oro`, `runa`) with `npx skills add duxweb/aula`.

## Storage and upload methods

System → Storage manages multiple local and S3 configurations. System → Upload settings selects the default storage, backend/direct upload and file limits. Storage keys are saved and displayed as entered for authorized storage administrators. Lumi uses the same signed-ticket flow for both methods. See the [storage guide](https://github.com/duxweb/aula/blob/main/docs/storage.md).

## Homepage

The site root `/` has a default welcome page with administration and API-documentation links. A source CMS module can take over the homepage through `kit.Web().Get("/{$}", handler)` or register its own site catch-all. Unknown URLs retain their normal 404 responses. API errors negotiate their format from `Accept`, defaulting to JSON; explicit successful JSON endpoints keep JSON. See the [HTTP guide](https://github.com/duxweb/aula/blob/main/docs/http.md).
