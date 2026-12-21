# Pomi

Go module `github.com/sboy99/pomi` (Go 1.27). Early stage: some packages may still be documented stubs.

## Layout

```
AGENTS.md                   project context (CLAUDE.md imports it)
cmd/pomi/                   binary entrypoint
assets/hq/                  source art (do not edit)
README.md                   install, quick start, sound licences (mirrors docs/index.html)
docs/index.html             GitHub Pages site (no build step, no external requests)
docs/commands.md            every command, alias and flag (tested against the CLI)
docs/install.sh             install script served from the site
docs/.nojekyll              turns Jekyll off for Pages
docs/menubar.md             user page for the menu bar
internal/                   packages (app, bus, cli, clock, config, daemon, ipc, machine, menubar, notify, sound, version, view, wording)
Makefile                    build, test, lint, fmt, check
.golangci.yml               lint config
.github/workflows/ci.yml    CI (test job, shell job: shellcheck and installer tests)
.github/workflows/release.yml  release on tag push
.goreleaser.yaml            release build, archives, checksums, Homebrew tap
scripts/                    installer test (install_test.sh)
docs/agents/                agent skill config: issue tracker, triage labels, domain docs
go.mod                      module definition
```

Verification: run `make check` (gofmt, vet, lint, race tests).

Update this section as directories are added.

## Agent skills

### Issue tracker

Issues are tracked in GitHub Issues for `sboy99/pomi` (via `gh`). See `docs/agents/issue-tracker.md`.

### Triage labels

Default vocabulary: `needs-triage`, `needs-info`, `ready-for-agent`, `ready-for-human`, `wontfix`. See `docs/agents/triage-labels.md`.

### Domain docs

Single-context. Project context lives in this file. See `docs/agents/domain.md`.
