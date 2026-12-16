# AGENTS.md — HarborMaster drydock template

Guidance for AI assistants and maintainers working in this repository
(`goharbormaster/drydock-template`, a HarborMaster drydock template).

## Layout

- `main.go` — plugin entry point (go-plugin serve, protocol 1 handshake)
- Schema definitions and the placeholder implementation — keep them
  minimal and generic; concrete platform/channel logic belongs in
  projects generated from this template
- `README.md` — template documentation: keep the setup steps and
  schema examples in sync with the skeleton code
- `.github/workflows/` — CI (vet, race tests, cross-builds incl.
  windows/arm64) and `release.yml` (tagged releases only)

## Build and test

```bash
go vet ./...
go test ./...
gofmt -l .              # must print nothing
CGO_ENABLED=0 GOOS=windows GOARCH=arm64 go build -trimpath -o /tmp/template-windows-arm64.hdp .
```

`go.mod` carries a `replace` to a sibling `harbormaster` checkout for
local development; CI rewrites it against a fresh SDK checkout. Keep
the module path generic (`harbormaster-drydock-template`) — generated projects rename it.

## Rules

- Protocol 1 (`HARBORMASTER_PLUGIN` / `HARBORMASTER_v1`) is additive
  only — never break older HarborMaster binaries.
- Every schema field needs a `Description` and a `Hint` (locales map
  is optional; the English hint is the fallback).
- Secrets are write-only: never log credential values or connection
  strings.
- Commits: one-line subjects. Releases: annotated `vX.Y.Z` tags from
  `main`; tags are immutable once pushed — fix forward with a patch tag.
- **No force-pushes** (branches or tags) without explicit maintainer
  instruction. Docs/CI-only pushes may use `[skip ci]` in the subject
  to avoid burning CI minutes.
- CI checkouts initialize SHA-256 repos
  (`GIT_DEFAULT_HASH`/`GIT_DEFAULT_OBJECT_FORMAT` + pre-checkout
  `git config`); keep new workflows consistent with that pattern.
- When the SDK changes, update this template in the same release
  cycle so generated projects start current.
