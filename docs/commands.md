# Commands

Every Pomi command, alias and flag. Aliases are interchangeable: `pomi purr`
and `pomi start` do the same thing. Command names are case-insensitive.

Run `pomi <command> --help` for the same list in your terminal.

## Commands

| Command | Aliases | What it does |
| --- | --- | --- |
| `start` | `purr`, `go`, `begin` | Start a focus session |
| `stop` | `quit`, `end`, `cancel` | Stop the session |
| `pause` | `loaf`, `hold` | Pause the running session |
| `resume` | `wake`, `continue`, `unpause` | Resume a paused session |
| `skip` | `hop`, `next` | Skip to the next phase |
| `peek` | `status`, `time`, `left` | Show what Pomi is doing |
| `watch` | `pet` | Bring Pomi's live view back |
| `version` | | Print the Pomi version |
| `completion` | | Generate the autocompletion script for `bash`, `zsh`, `fish` or `powershell` |
| `help` | | Help about any command |

## Flags for `start`

| Flag | Aliases | Default | What it does |
| --- | --- | --- | --- |
| `--pomo` | `--focus`, `--work` | | Focus length, for example `25m` |
| `--doro` | `--break`, `--rest` | | Break length, for example `5m` |
| `--lives`, `-l` | `--rounds` | `4` | Number of rounds; `0` runs until stopped |
| `--mood`, `-m` | | `kitten` | Session mood: `kitten` (short) or `tiger` (long) |
| `--whiskers` | `--warn` | `30s` | Warn this long before a phase ends; `0` turns it off |
| `--hush` | `--mute`, `--silent` | | Silence sound |
| `--no-notify` | | | Disable notifications |
| `--quiet`, `-q` | `--background`, `-b` | | Start in the background and return |
| `--foreground` | | | Run the session in this process, without the daemon (hidden from `--help`) |

## Global flags

| Flag | Aliases | What it does |
| --- | --- | --- |
| `--version`, `-v` | | Print the Pomi version (same as `pomi version`) |
| `--help`, `-h` | | Help for any command |

The other commands take no flags besides `--help`.

## Internal commands

Hidden from `--help`; Pomi uses them to manage its background daemon.

| Command | What it does |
| --- | --- |
| `daemon` | Group for the daemon commands (hidden) |
| `daemon run` | Run the daemon in the foreground |
| `daemon shutdown` | Stop the background daemon |

## Menu bar

On macOS the menu bar shows the live session. See [the menu bar page](menubar.md).
