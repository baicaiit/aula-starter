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

- For small style, column, width, label, or copy changes, start with the target page JSON or locale file. Use a browser when the result depends on layout or interaction.
- For larger page changes (new pages, new components/events/actions, layout restructuring, or new interactions), first inspect existing module patterns and the relevant Lumi component schema with targeted searches (`lumi-check describe` / docs / sibling page JSON). Do not edit large page structures blindly.
- For feature changes, start in the target module. Check the framework source when the schema or docs leave behavior unclear. Inspect bundled assets only to resolve a build-specific question.
- Batch related edits (page JSON, locales, Go handlers, extensions, docs) in one pass instead of re-reading files after each small change.
- Run the affected module's page tests when available. For the starter's frontend and icon handlers, run `go test -count=1 -run '^Test(Frontend|Favicon)' .`; for JS extensions, run `node --test tests/*.test.mjs`.
- Rerun affected checks after fixes. Use the full checks above for backend or cross-cutting changes and before merging.
