# 🍅 pomodoro-go
> A terminal Pomodoro timer with session tracking and stats

`pomodoro-go` is a cross-platform terminal Pomodoro app written in Go. It runs on Linux, macOS, and Windows, stores session history locally, shows daily and all-time stats, and ships with a Bubble Tea TUI plus desktop notifications.

## Install

### macOS / Linux (curl)

```sh
curl -fsSL https://raw.githubusercontent.com/Ramyprojs/pomodoro-go/main/scripts/install.sh | sh
```

### Windows (PowerShell)

```powershell
irm https://raw.githubusercontent.com/Ramyprojs/pomodoro-go/main/scripts/install.ps1 | iex
```

### From source

```sh
git clone https://github.com/Ramyprojs/pomodoro-go
cd pomodoro-go
make install
```

## Commands

```sh
# start the TUI
pomo
pomo start

# override durations for the current run only
pomo start --work 50 --short 10 --long 20 --no-notify

# inspect or change config
pomo config show
pomo config set work_duration 50
pomo config reset

# view statistics
pomo stats
pomo stats --today
pomo stats --week
pomo stats --json

# print version
pomo version
pomo --version
```

## Config

The config file is created automatically on first run.

- Linux/macOS: `~/.pomodoro-go/config.yaml`
- Windows: `%APPDATA%\pomodoro-go\config.yaml`

Default config values:

```yaml
work_duration: 25
short_break: 5
long_break: 15
rounds_before_long: 4
auto_start_breaks: false
auto_start_work: false
max_history: 500
notify_enabled: true
notify_sound: true
```

## Keybindings

| Key | Action |
| --- | --- |
| `Space` | Pause or resume the timer |
| `R` | Reset the current session |
| `S` | Skip to the next session |
| `N` | Add or edit a note for the current session |
| `Enter` | Start the next session after completion |
| `Tab` | Toggle the right-side stats panel |
| `?` | Toggle the help overlay |
| `Q` / `Ctrl+C` | Quit and save the current session |

## Features

- Cross-platform terminal UI powered by Bubble Tea
- Work, short break, and long break sequencing
- Local BoltDB session history
- YAML configuration file
- Desktop notifications with best-effort fallback behavior
- Daily and all-time stats in the CLI and in the TUI
- Release automation with GoReleaser and GitHub Actions

## Screenshots

Screenshots coming soon.

## Development

```sh
make build
make test
make build-all
make clean
```

The generated binary is named `pomo`.

## License

MIT
