# Contributing to HarborMaster drydock template

Thanks for your interest in improving this drydock template
for HarborMaster plugins! For community standards, see
[CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md); for the org-wide rules, see
the main [harbormaster repository](https://github.com/goharbormaster/harbormaster).

## Getting started

- Requires Go 1.27+ (see `go.mod`).
- This template is meant to be copied (GitHub "Use this template") and
  then renamed: change the module path (`harbormaster-drydock-template`), the plugin name,
  and the schema fields to match your platform/channel.
- Build and test (side-by-side with a `harbormaster` checkout — the
  `replace` directive in `go.mod` points at it):

  ```bash
  go vet ./...
  go test ./...
  gofmt -l .   # must print nothing
  ```

- Cross-compile check (releases ship linux/amd64, linux/arm64,
  windows/amd64, windows/arm64, darwin/amd64, darwin/arm64):

  ```bash
  CGO_ENABLED=0 GOOS=windows GOARCH=arm64 go build -trimpath -o /tmp/template-windows-arm64.hdp .
  ```

## Pull requests

- Branch from `main` with a prefixed slug: `feat/<slug>`,
  `fix/<slug>`, `docs/<slug>`, `ci/<slug>`, `chore/<slug>`
- One-line commit subjects (see the PR template checklist); squash
  merges land as a single commit, so write the subject to read well
  standalone in this repo's history
- Keep the template generic and minimal: platform-specific logic
  belongs in the generated project, not here. Schema examples must
  carry descriptions **and** hints (the HarborMaster UI renders both)
- Update `README.md` whenever the skeleton, schemas, or workflows
  change, and add a `changelogs/<version>.md` entry for user-visible
  template changes
- CI must be green (vet, race tests, cross-builds); Dependabot
  GitHub-Actions PRs may auto-merge after checks pass

## Releases

Releases are cut from annotated `v*` tags on `main` by
`.github/workflows/release.yml` (binaries + `checksums.txt`). Tags are
immutable once published — fix forward with a new patch tag.
