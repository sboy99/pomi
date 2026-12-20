# Menu bar

While the Pomi daemon runs, the macOS menu bar shows the live session as plain
text: a cat face and the timer. There are no icons. Close the terminal and the
menu bar keeps going.

```text
0_0 18:42
```

## Faces

The face alone tells you the state.

| Face | Title example | Meaning |
| --- | --- | --- |
| `o_o` | `o_o` | Idle. No session is running. |
| `0_0` | `0_0 18:42` | Focus time (a pomo) is counting down. |
| `-_-` | `-_- 4:10` | Break time (a doro) is counting down. |
| `o_0` | `o_0 18:42` | Paused (loafing). The time is frozen. |
| `O_O` | `O_O 0:30` | The last 30 seconds of a running phase. |
| `^_^` | `^_^` | The session just finished. After 5 seconds it goes back to `o_o`. |

The warning window follows the session's `--whiskers` setting (30 seconds by
default). A paused phase keeps `o_0` even inside it.

The title is padded with spaces to a minimum width so the item does not jump as
the digits change.

## Menu

When idle:

```text
Start kitten  25 / 5
Start tiger   50 / 10
─────────
Mute sounds
Notifications
─────────
About Pomi
Quit Pomi
```

While a session runs or is paused:

```text
Pomo 2 of 4 · 18:42
─────────
Loaf            (Wake while paused)
Hop
Stop
─────────
Mute sounds
Notifications
─────────
About Pomi
Quit Pomi
```

- **Start kitten / Start tiger** begin a 25/5 or a 50/10 session.
- **Loaf** pauses, **Wake** resumes, **Hop** skips to the next phase (not
  available in the last doro of the last life).
- **Stop** ends the session. Pomi and the menu bar stay; the title goes back to `o_o`.
- **Mute sounds** and **Notifications** are toggles with a check mark. They take
  effect at once, even mid-session, and last until the daemon exits. They do not
  change your config file.
- **About Pomi** opens https://github.com/sboy99/pomi in your browser.
- **Quit Pomi** quits everything (see below).

## Quit Pomi quits everything

Quit Pomi stops any running session, discards its state, and ends the daemon.
It never asks for confirmation. Afterwards `pomi peek` says Pomi is not running
and the menu bar item is gone. To only end a session, use **Stop** or `pomi stop`.

## Options

Options live in the `[menubar]` table of the config file, read once when the
daemon starts. The file is `$POMI_CONFIG` if set, else
`$XDG_CONFIG_HOME/pomi/config.toml`, else `~/.config/pomi/config.toml`. A missing
file means the defaults.

```toml
[menubar]
enabled   = true   # show the menu bar at all
min_width = 10     # minimum title width in characters, 6 to 20
show_time = true   # false shows the face only
warn_face = true   # false keeps the phase face in the last 30 seconds
```

| Key | Default | Meaning |
| --- | --- | --- |
| `enabled` | `true` | Show the menu bar at all. |
| `min_width` | `10` | Minimum title width in characters, 6 to 20. A longer title is never cut. |
| `show_time` | `true` | `false` shows the face only (and no padding). |
| `warn_face` | `true` | `false` keeps the phase face in the last warning window. |

An unknown key or an invalid value is an error that names the file and key, and
the daemon does not start until it is fixed.

## Turning the menu bar off

Any of these, strongest first:

1. `pomi daemon run --no-menubar` (hidden flag, for debugging).
2. `POMI_MENUBAR=0` in the environment (`1` turns it on over the file).
3. `enabled = false` in `[menubar]`.

Without the menu bar the daemon runs as before, and exits after 30 idle minutes.
With it, the daemon stays up until you choose Quit Pomi.
