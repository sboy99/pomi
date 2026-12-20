# Pomi

Go module `github.com/sboy99/pomi` (Go 1.27). Project is being restarted: no source code yet.

## Layout

```
AGENTS.md        project context (CLAUDE.md imports it)
go.mod           module definition
docs/agents/     agent skill config: issue tracker, triage labels, domain docs
```

Update this section as directories are added.

## Agent skills

### Issue tracker

Issues are tracked in GitHub Issues for `sboy99/pomi` (via `gh`). See `docs/agents/issue-tracker.md`.

### Triage labels

Default vocabulary: `needs-triage`, `needs-info`, `ready-for-agent`, `ready-for-human`, `wontfix`. See `docs/agents/triage-labels.md`.

### Domain docs

Single-context. Project context lives in this file. See `docs/agents/domain.md`.
