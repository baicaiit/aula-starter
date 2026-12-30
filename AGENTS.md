# Repository Guide for AI Agents

`aula-starter` is the starter Go 1.27+ application template wiring `github.com/duxweb/aula` and `github.com/duxweb/aula-modules`.

## Build, Format & Test

- `gofmt -l .` (must be empty)
- `go vet ./...`
- `go test -race -count=1 ./...`

## Global English-First Code Standard

- **All source code (Go/JS), comments, built-in prompts, assistant presets, error messages, and test names/fixtures MUST be written in English.**
- Non-English UI strings belong strictly in `locales/<locale>.json` (e.g. `locales/zh-CN.json`) and localized docs (`*.zh-CN.md`).

## Change Workflow

Keep edits fast and token-efficient:

- For small, localized style, column, width, label, or copy changes, edit the target page JSON / locale file directly. Do not inspect framework source, minified Lumi bundles, or run browser layout experiments.
- For larger page changes (new pages, new components/events/actions, layout restructuring, or new interactions), first inspect existing module patterns and the relevant Lumi component schema with targeted searches (`lumi-check describe` / docs / sibling page JSON). Do not edit large page structures blindly.
- For feature changes, first search the target module only. Inspect framework internals or `lumi-admin.js/css` only when the native JSON DSL cannot express the requirement or when component schema/docs leave behavior unclear.
- Batch related edits (page JSON, locales, Go handlers, extensions, docs) in one pass instead of re-reading files after each small change.
- Validate once at the end with the narrowest relevant check (for page-only edits, `go test ./app/card/admin -run TestCardModulePages -count=1`; for JS extensions, `node --test public/admin/ext/*.test.mjs`). Reserve full `gofmt`, `go vet`, and `go test` runs for larger or backend changes.
