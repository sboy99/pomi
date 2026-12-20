# Pomi

Go module `github.com/sboy99/pomi` (Go 1.27). Early skeleton: packages are documented stubs.

## Layout

```
AGENTS.md                   project context (CLAUDE.md imports it)
cmd/pomi/                   binary entrypoint
assets/hq/                  source art for icons (do not edit)
scripts/icons.sh            rebuilds internal/menubar/assets from assets/hq
internal/                   packages (real: app, bus, cli, clock, config, machine, notify, sound, view, wording; doc.go stubs: daemon, ipc, menubar)
Makefile                    build, test, lint, fmt, check
.golangci.yml               lint config
.github/workflows/ci.yml    CI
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
