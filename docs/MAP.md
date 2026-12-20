# Pomi map

Pomi is a cat-themed Pomodoro timer for the terminal and the macOS menu bar, written in Go. This file is the single source of truth for building v0.1. Work through the tickets in order, one branch and one PR each.

**How to use this file with Claude Code:** put it at the repo root as `MAP.md`, then start each session with:

> Read MAP.md. Implement the next ticket that is not marked done, following the code rules. Write tests first for session, config and control. Stop when the ticket's "Done when" check passes and tell me how to try it.

Mark a ticket done by changing `[ ]` to `[x]` in the ticket list when its PR merges.

---

## 1. Product

- Repo: `github.com/sboy99/pomi` (new, Go module of the same name).
- Platform: macOS first. Linux builds work without the menu bar. Windows is out of scope for v0.1.
- A **session** is a number of **lives** (rounds). Each life is a **focus** phase (a "pomo") then a **break** phase (a "doro").
- Two presets:

| Code name | Display name | Focus  | Break  |
| --------- | ------------ | ------ | ------ |
| `short`   | kitten       | 25 min | 5 min  |
| `long`    | tiger        | 50 min | 10 min |

- Default: kitten, 4 lives, all sounds and notifications on.
- Every session runs inside a background **agent** that owns the menu bar. The terminal view is only a window onto it, so closing the terminal never stops the timer.
- When a session ends or is stopped, the timer stops but Pomi stays in the menu bar, idle, with **Start kitten**, **Start tiger** and **Quit Pomi**.

Not in v0.1: history, stats, a long break after 4 lives, config files.

## 2. Commands and aliases

Code uses plain names only. Cat words exist only as cobra aliases and in user-facing text.

| Command (file)         | Aliases                       | What it does                                            |
| ---------------------- | ----------------------------- | ------------------------------------------------------- |
| `start` (`start.go`)   | `purr`, `go`, `begin`         | Starts a session in the agent, then shows the live view |
| `pause` (`pause.go`)   | `loaf`, `hold`                | Pauses the running session                              |
| `resume` (`resume.go`) | `wake`, `continue`, `unpause` | Carries on after a pause                                |
| `skip` (`skip.go`)     | `hop`, `next`                 | Skips to the next phase                                 |
| `status` (`status.go`) | `peek`, `time`, `left`        | Prints one line: phase, time left, life                 |
| `stop` (`stop.go`)     | `quit`, `end`, `cancel`       | Ends the session and prints the summary                 |
| `version`              |                               | Prints the version                                      |

Commands are matched case-insensitively and a leading dash is tolerated (`pomi Pause`, `pomi --pause`). Unknown commands get a hint: `Did you mean pomi pause?`. `pomi help` lists cat and plain names side by side.

### Flags on `start`

| Flag            | Aliases                                                  | Default   | Meaning                                     |
| --------------- | -------------------------------------------------------- | --------- | ------------------------------------------- |
| `--mood`        | values `kitten`/`short`/`classic`, `tiger`/`long`/`deep` | `kitten`  | Preset                                      |
| `--pomo`        | `--focus`, `--work`                                      | from mood | Focus length, e.g. `40m`                    |
| `--doro`        | `--break`, `--rest`                                      | from mood | Break length, e.g. `8m`                     |
| `--lives`       | `--rounds`                                               | `4`       | Rounds; `0` = until stopped                 |
| `--whiskers`    | `--warn`                                                 | `30s`     | How early the warning ping plays            |
| `--no-paws`     | `--no-ticks`                                             | off       | No paw ticks                                |
| `--hush`        | `--mute`, `--silent`                                     | off       | No sounds, notifications stay               |
| `--no-notify`   |                                                          | off       | No desktop notifications                    |
| `-q`, `--quiet` | `--background`, `-b`                                     | off       | Start in the agent and return; no live view |

Examples:

```text
pomi purr                          # kitten 25/5, 4 lives
pomi purr --mood tiger             # 50/10
pomi purr --pomo 40m --doro 8m --lives 3
pomi purr -q                       # background, prints one line and exits
pomi loaf / pomi wake / pomi peek / pomi hop / pomi stop
```

`-q` output: `Pomi is purring in the background · tiger 50/10 · 4 lives · ends 1:40 AM`.
Only one session at a time: a second `start` prints `Pomi is already purring` plus the status line.

## 3. Session timing and cues

For every phase, cues fire at fixed offsets. With focus F and break B:

| Cue                | When                                                      | Sound file                                                       | Also                         |
| ------------------ | --------------------------------------------------------- | ---------------------------------------------------------------- | ---------------------------- |
| Focus start        | 0 s into focus                                            | `start-chime.wav`                                                | notification on phase change |
| Paw ticks          | each second for the first 10 s of focus                   | `paw.wav`                                                        | skipped with `--no-paws`     |
| Warning            | `whiskers` (30 s) before focus ends and before break ends | `ping.wav`                                                       | notification                 |
| Countdown          | 4 s before focus ends and before break ends               | `countdown.wav` (one 3.55 s clip of 4 double-beeps, played once) |                              |
| Break start        | 0 s into break                                            | none                                                             | notification                 |
| Notification sound | every Pomi notification                                   | `ping.wav`                                                       |                              |

Rules:

- Pause freezes the remaining time and holds pending cues; resume re-schedules them from the remaining time. A cue whose time passed during a skip is dropped, not replayed.
- If a phase is shorter than a cue's offset (e.g. a 20 s break with a 30 s warning), that cue is skipped.
- Next life starts with the start chime.

## 4. Sounds

Final files are in the project's `pomi/soundboard/` folder: `start-chime.wav`, `ping.wav`, `countdown.wav`, `beep.wav`, `paw.wav`. Copy them to `internal/sound/assets/` and embed with `go:embed`.

- macOS plays with `afplay`; Linux with `paplay` or `aplay`; otherwise the terminal bell.
- A WAV with the same name in `~/.config/pomi/sounds/` overrides the embedded one.
- `start-chime.wav`, `ping.wav`, `countdown.wav` and `beep.wav` were extracted from a YouTube study video. They are fine for a personal build; before any public release, replace them with original sounds and keep the video ones for the override folder only. `paw.wav` is Pomi's own (regenerated by `tools/gensounds`).

## 5. Terminal live view

No progress bar. Pomi's face, the phase, time left, lives and the clock time the phase ends, redrawn in place once a second.

```text
   /\_/\     POMO · hunting          life ●●○○ · kitten
  ( o.o )    18:42 left              done at 11:04 PM
   > ^ <     space loaf · s skip · q quit

   /\_/\     DORO · napping  ᶻ ᶻ     life ●●○○ · kitten
  ( -.- )    3:20 left               back at 11:09 PM
   > ^ <     space loaf · s skip · q quit

   /\_/\     LOAFING · paused        life ●●○○ · kitten
  ( ^.^ )    18:42 left, frozen      paused 2 min
   > ^ <     space wake · s skip · q quit
```

| State     | Face                 | Time colour           |
| --------- | -------------------- | --------------------- |
| Focus     | `( o.o )`            | pink                  |
| Break     | `( -.- )` + cyan zzz | cyan                  |
| Paused    | `( ^.^ )`            | grey, dimmed          |
| Last 30 s | `( O.O )`            | yellow, with `🔔 30s` |

Keys: `space` pause/resume, `s` skip, `q` or `Ctrl+C` stop the session. Closing the window only detaches. With `NO_COLOR` or a non-UTF-8 terminal, drop colours and dots, keep the layout.

## 6. macOS menu bar

- Library: `github.com/fyne-io/systray` (needs cgo and Xcode Command Line Tools). Built only on darwin; a no-op elsewhere.
- Icon: one round cute full-colour cat face (white face, dark outline, pink ears and blush), 18 pt with @2x. Tiger mood uses an orange tiger-cub version with black stripes, cream ears and a white muzzle.

| State  | Icon eyes               | Title          |
| ------ | ----------------------- | -------------- |
| Focus  | open                    | `18:42`        |
| Break  | sleepy closed, cyan zzz | `4:10`         |
| Paused | happy closed            | `18:42` dimmed |
| Idle   | happy closed            | none           |

- Icon files: `internal/menubar/icons/{short,long}/{focus,break,paused,idle}.png` and `@2x`. They still need to be drawn (ticket 14).
- Menu while running: life `2 of 4`, Pause or Resume, Skip, Stop. Menu when idle: Start kitten, Start tiger, Quit Pomi.

## 7. Architecture

The `session` package is the domain and does no I/O. Outputs plug in as listeners. Only `cmd/pomi/main.go` knows concrete types.

```text
pomi/
  cmd/pomi/main.go          builds real dependencies, runs the CLI
  internal/
    cli/                    thin cobra commands: parse, validate, delegate
      root.go start.go pause.go resume.go skip.go status.go stop.go flags.go
    config/                 Settings, presets, duration parsing, validation
    session/                domain, no I/O
      phase.go              Phase, PhaseKind (Focus, Break)
      plan.go               Plan: ordered phases for a session
      cue.go                Cue, CueKind, schedule per phase
      runner.go             Runner: Run, Pause, Resume, Skip, Stop, State
      state.go              State snapshot for views and status
      event.go              Event, Listener
    clock/                  Clock interface, real.go, fake.go
    sound/                  Player, afplay_darwin.go, player_other.go, assets/, override.go, listener.go
    notify/                 Notifier, osascript_darwin.go, notify_linux.go, listener.go
    view/                   render.go face.go style.go keys.go
    control/                protocol.go server.go client.go  (Unix socket, JSON lines)
    agent/                  agent.go spawn.go lock.go log.go
    menubar/                menubar_darwin.go menubar_other.go icons/
  tools/gensounds/          regenerates paw.wav
  docs/install.sh           served by GitHub Pages
  .github/workflows/ci.yml  .golangci.yml  .goreleaser.yaml  Makefile  README.md  go.mod
```

| Package                              | Depends on                           |
| ------------------------------------ | ------------------------------------ |
| `session`                            | `clock` interface only               |
| `config`                             | nothing                              |
| `cli`                                | `config`, `control`, `agent`, `view` |
| `agent`                              | `session`, `control`, listeners      |
| `control`                            | `session` types                      |
| `sound`, `notify`, `view`, `menubar` | `session` types                      |

Key interfaces (declared by the consumer):

```go
type Clock interface { Now() time.Time; NewTimer(d time.Duration) Timer }
type Timer interface { C() <-chan time.Time; Stop() bool }
type Listener interface { OnEvent(e Event) }
type Player interface { Play(name string) error }
type Notifier interface { Notify(title, body string) error }
type Controller interface {
    Pause() error; Resume() error; Skip() error; Stop() (Summary, error); Status() (State, error)
}
```

Control: the agent listens on `$TMPDIR/pomi.sock`; each request is one JSON line `{"cmd":"pause"}`, each reply one JSON line. A lock file ensures one agent. `start` spawns the agent detached (`setsid`) if it is not running. The agent logs to `~/Library/Logs/pomi.log` (Linux: `~/.local/state/pomi/pomi.log`).

## 8. Code rules

- Exported methods read like a short list of named steps; each step is an unexported method that does one thing. Functions stay under about 30 lines and one level of nesting.

```go
func (r *Runner) Run(ctx context.Context) error {
    for r.hasNextPhase() {
        if err := r.runPhase(ctx, r.nextPhase()); err != nil {
            return err
        }
    }
    r.finish()
    return nil
}
```

- **S**: one package, one job; `cli` only parses and calls one method.
- **O**: the runner emits `Event`s to `Listener`s; new outputs never change the runner.
- **L**: real, fake and no-op implementations are interchangeable; tests use `clock.Fake`, a recording `Player` and `Notifier`.
- **I**: small interfaces, declared where they are used.
- **D**: depend on interfaces; inject through `New…` constructors; no globals except embedded assets.
- Errors wrapped with `%w`; user-facing wording in Pomi's voice only in `cli`.
- Platform code split by build tags, never `runtime.GOOS` checks.
- `context.Context` for cancellation; no real sleeps in tests.
- Table-driven tests next to the code; `session` at 90%+ coverage.
- CI: `gofmt`, `go vet`, `golangci-lint` (revive, gocyclo 10, funlen 40), `go test -race`.
- Conventional Commits: `feat(session): add pause and resume`.

## 9. Tickets

Branch `pomi-<n>-<slug>`, PR title `POMI-<n>: <title>`. Done = CI green + "Done when" passes on a Mac + PR approved.

### Phase 1 · Foundation

- [ ] **POMI-1 Repo setup.** `go.mod`, Makefile (build, test, lint), `.golangci.yml`, GitHub Actions on macOS and Linux. _Done when:_ CI is green on an empty main. _Needs:_ none.
- [ ] **POMI-2 CLI skeleton.** `cmd/pomi/main.go`, `cli/root.go`, `version`, one file per command with aliases, case-insensitive matching, typo hints. _Done when:_ `pomi PAUSE` and `pomi loaf` reach the same command. _Needs:_ 1.
- [ ] **POMI-3 Config and presets.** `config.Settings`, presets, every flag with aliases, duration parsing, validation. _Done when:_ `pomi purr --focus 40m --break 8m` prints the plan. _Needs:_ 2.

### Phase 2 · Timer engine

- [x] **POMI-4 Clock.** Interface, `Real`, `Fake` with `Advance`. _Done when:_ fake-clock tests fire timers in order. _Needs:_ 1.
- [x] **POMI-5 Phases and plan.** `Phase`, `PhaseKind`, `Plan` built from plain values (focus, break, rounds); the agent maps `Settings` to a Plan so `session` never imports `config`. _Done when:_ table tests cover kitten, tiger and custom. _Needs:_ 3.
- [x] **POMI-6 Cue schedule.** Cues per section 3. _Done when:_ tests list exact cue times for 25/5 and 50/10, including short-phase skips. _Needs:_ 5.
- [x] **POMI-7 Runner.** State machine with Run, Pause, Resume, Skip, Stop, State; emits Events. _Done when:_ every transition is tested with the fake clock, including pause during a countdown. _Needs:_ 4, 6.

### Phase 3 · Output in the foreground

- [ ] **POMI-8 Sound.** Player, afplay, fallback, embedded assets, override folder, sound listener, `--hush`, `--no-paws`. _Done when:_ a focus start plays the chime on macOS. _Needs:_ 7.
- [ ] **POMI-9 Notifications.** Notifier, osascript, listener with Pomi's messages, `--no-notify`. _Done when:_ warnings and phase changes notify on macOS. _Needs:_ 7.
- [ ] **POMI-10 Terminal view.** Renderer, faces, colours, `NO_COLOR` fallback, keys. _Done when:_ a foreground session shows and updates the view. _Needs:_ 7.

### Phase 4 · Agent and control

- [ ] **POMI-11 Control protocol.** Request/response types, socket server and client, timeouts. _Done when:_ client/server tests pass over a temp socket. _Needs:_ 7.
- [ ] **POMI-12 Agent.** Single-instance lock, detached spawn, log file, agent owns runner and listeners. _Done when:_ `pomi purr` survives closing the terminal. _Needs:_ 8, 9, 11.
- [ ] **POMI-13 Control commands.** `pause`, `resume`, `skip`, `status`, `stop` via client; `start` attaches the view; `-q`. _Done when:_ all commands work against a running agent. _Needs:_ 10, 12.

### Phase 5 · Menu bar

- [ ] **POMI-14 Icons.** Kitten and tiger sets (focus, break, paused, idle, @2x), embedded. _Done when:_ icons look right on light and dark menu bars. _Needs:_ 1.
- [ ] **POMI-15 Menu bar.** systray listener: icon, timer title, running menu, idle menu with Start and Quit. _Done when:_ the menu bar tracks a session and can start the next one. _Needs:_ 12, 14.

### Phase 6 · Release

- [ ] **POMI-16 Summary.** End-of-session summary in the terminal and a final notification. _Done when:_ `stop` and a finished session both print it. _Needs:_ 13.
- [ ] **POMI-17 Release builds.** README, licence, sound credits, goreleaser (darwin and linux, amd64 and arm64, checksums), Homebrew tap `sboy99/homebrew-tap`, v0.1.0 tag. _Done when:_ `brew install sboy99/tap/pomi` gives a working Pomi. _Needs:_ all above.
- [ ] **POMI-18 Install script.** `docs/install.sh` served by GitHub Pages: detect OS and CPU, download the matching release, verify SHA-256, install to `~/.local/bin` (or `POMI_INSTALL_DIR`), clear the macOS quarantine flag, print PATH help; `POMI_VERSION` pins a version; re-running upgrades. _Done when:_ the one-liner works on a clean Mac and on Linux. _Needs:_ 17.

Install commands for the README:

```bash
brew install sboy99/tap/pomi
curl -fsSL https://sboy99.github.io/pomi/install.sh | bash
```
