# Menu bar

While the Pomi daemon runs, the macOS menu bar shows the live session like the
system timer item: the timer symbol, a thin gap, then the time. Close the
terminal and the menu bar keeps going.

## Look

- **Symbol.** The system `timer` symbol on the left. It follows light and dark
  menu bars and the highlight when you click the item.
- **Time.** `m:ss` or `mm:ss` in the system menu bar font, with monospaced
  digits and the default label colour, centred with the symbol (the baseline is
  lowered slightly) and level with the neighbouring items.
- **Width.** The time is not padded, exactly like the system timer, so the gap
  between symbol and digits matches it. The item grows by one digit once, at
  `9:59` to `10:00`. For a fixed width, set `min_width = 5`: the time is padded
  on the left with non-breaking spaces.
- **States.** Idle shows the symbol alone. A running pomo or doro shows the
  time counting down. Paused shows the frozen time. When a session ends the
  symbol is shown alone again.

The first time it runs, the item is placed next to the battery. Hold Cmd and
drag it to move it; macOS remembers where you put it.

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
- **Stop** ends the session. Pomi and the menu bar stay; the item goes back to the symbol alone.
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
min_width = 0      # minimum time width in characters, 0 to 20 (0 = no padding)
show_time = true   # false shows the symbol only
```

| Key | Default | Meaning |
| --- | --- | --- |
| `enabled` | `true` | Show the menu bar at all. |
| `min_width` | `0` | Minimum time width in characters, 0 to 20; 0 means no padding. A longer time is never cut. |
| `show_time` | `true` | `false` shows the symbol only. |

The old `warn_face` key is gone and now counts as an unknown key. An unknown key or an invalid value is an error that names the file and key, and
the daemon does not start until it is fixed.

## Turning the menu bar off

Any of these, strongest first:

1. `pomi daemon run --no-menubar` (hidden flag, for debugging).
2. `POMI_MENUBAR=0` in the environment (`1` turns it on over the file).
3. `enabled = false` in `[menubar]`.

Without the menu bar the daemon runs as before, and exits after 30 idle minutes.
With it, the daemon stays up until you choose Quit Pomi.
