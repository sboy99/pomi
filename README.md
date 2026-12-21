# Pomi

Pomi is a cat who runs your Pomodoro in the terminal and the macOS menu bar.

Site: <https://sboy99.github.io/pomi/>

## Install

Homebrew:

```
brew install sboy99/tap/pomi
```

Or without Homebrew (macOS and Linux):

```
curl -fsSL https://sboy99.github.io/pomi/install.sh | bash
```

## Quick start

```
pomi purr    # start a focus session
pomi loaf    # pause
pomi wake    # resume
pomi hop     # skip to the next phase
pomi peek    # see what Pomi is doing
pomi stop    # stop the session
```

Every command, alias and flag: [docs/commands.md](docs/commands.md).

## Menu bar

On macOS Pomi lives in the menu bar as a timer symbol and the time, such as
`18:42`, with a click menu to start, loaf, hop and quit. See [docs/menubar.md](docs/menubar.md).

## Sounds and licences

| What | Licence |
| --- | --- |
| Pomi source code | MIT, see [LICENSE](LICENSE) |
| Bundled sounds (`start-chime.wav`, `ping.wav`, `countdown.wav`) | Personal use only. Origin and licence are not recorded, so they are not cleared for redistribution. Marked by `internal/sound/assets/PERSONAL-USE`; stable releases are blocked until they are replaced with original or licensed sounds. |

## Development

- `make build`: build the `pomi` binary into `bin/`
- `make test`: run the tests
- `make check`: run the format check, vet, lint and tests
