# ghostty-switch

Interactive CLI for switching [Ghostty](https://ghostty.org) terminal settings — themes, fonts, and named profiles — without manually editing config files.

ghostty-switch writes your selections to an override file, then asks the Ghostty it runs in to reload, so most changes show up right away.

## Features

- **Theme switching** — browse themes interactively via fzf, with optional curated shortlist
- **Font switching** — pick from pre-configured font combos (family + size)
- **Profile switching** — apply named profiles that set any combination of Ghostty settings
- **Current settings** — display the active override file contents
- **Reset** — clear every override and go back to your own Ghostty config

## Requirements

- [Ghostty](https://ghostty.org) terminal
- [fzf](https://github.com/junegunn/fzf) for interactive selection
- Go 1.27.5+ (to build from source)

## Installation

### From source

```bash
git clone https://github.com/jakewan/ghostty-switch.git
cd ghostty-switch
just build    # builds to bin/ghostty-switch
just install  # installs to ~/.local/bin
```

Tool versions are managed by [mise](https://mise.jdx.dev/) — run `mise install` to set up Go and other dev tools.

## Usage

```
ghostty-switch theme [--all]        # Interactive theme picker (curated list or all)
ghostty-switch font                 # Interactive font picker
ghostty-switch profile <name>       # Apply a named profile
ghostty-switch profile --list       # List available profiles
ghostty-switch current              # Show current override file contents
ghostty-switch reset                # Clear all overrides
```

### Global flags

These go before the command, as in `ghostty-switch --config <path> theme`.

```
--config <path>    Path to config file (default: $XDG_CONFIG_HOME/ghostty-switch/config.yml,
                   or ~/.config/ghostty-switch/config.yml when that is unset or not absolute)
```

## Configuration

ghostty-switch reads a YAML config file at `$XDG_CONFIG_HOME/ghostty-switch/config.yml` on Linux and macOS. When `XDG_CONFIG_HOME` is unset or not an absolute path, that is `~/.config/ghostty-switch/config.yml`.

```yaml
# Required: path to the Ghostty override file
override-file: ~/.config/ghostty/override

# Optional: curated theme list (file path or inline list)
curated-themes:
  - Catppuccin Mocha
  - Gruvbox Dark
  - TokyoNight

# Optional: font combos for interactive selection
fonts:
  - name: Default
    family: JetBrains Mono
    size: 14
  - name: Presentation
    family: JetBrains Mono
    size: 20

# Optional: named profiles (any Ghostty config keys)
profiles:
  coding:
    theme: Catppuccin Mocha
    font-family: JetBrains Mono
    font-size: "14"
  presentation:
    theme: Gruvbox Light
    font-family: JetBrains Mono
    font-size: "20"
```

### Connect it to Ghostty

Add the override file to the end of your Ghostty config, using the same absolute or `~/` path as `override-file`:

```
config-file = ?~/.config/ghostty/override
```

Without this line, your selections are saved but Ghostty doesn't read them. The `?` keeps Ghostty from reporting an error while the file doesn't exist yet. If you have several `config-file` lines, put this one last, because later files win.

Give `override-file` a file of its own, never your main Ghostty config: ghostty-switch replaces the whole file on every change.

Ghostty reads its config from these places. Edit the one you already use:

- **macOS default:** `~/Library/Application Support/com.mitchellh.ghostty/config.ghostty`
- **Linux default, also read on macOS:** `$XDG_CONFIG_HOME/ghostty/config.ghostty`, or `~/.config/ghostty/config.ghostty` when that is unset

Before Ghostty 1.3.0 the file is named `config`, which newer versions still read.

To check the setup, run one of your profiles in Ghostty, such as `ghostty-switch profile presentation`. The change should appear, or appear once you press the shortcut it prints.

## How it works

`theme`, `font` and `profile` write the selected settings to the override file specified in your config. Every write replaces the entire file to prevent stale settings from accumulating.

The theme picker shows the theme your Ghostty config sets. It asks Ghostty, so that includes one you set yourself, while `current` lists only the override file. When Ghostty can't be asked, the picker opens without it.

`reset` removes every setting from the override file, so your own Ghostty config applies again. It leaves the file itself in place, because Ghostty reports an error for a missing file if your `config-file` line has no `?`.

Ghostty doesn't watch its config files, so ghostty-switch then sends it the signal it reloads on (`SIGUSR2`). The reload covers every window, tab and split of the Ghostty you ran the command in, and applies any other pending edits to your Ghostty config too. Some settings, such as `background-opacity` on macOS, only change after Ghostty restarts, and a terminal whose font size you changed by hand keeps that size.

ghostty-switch prints the shortcut for reloading by hand instead when it can't tell which Ghostty to signal, as inside tmux or over SSH, or when the signal fails. It does the same unless the terminal reports its version as Ghostty 1.2.0 or later, since the signal would close an older one.

## Development

```bash
just build      # Build binary to bin/
just test       # Run all tests
just lint       # Run golangci-lint
```

Git hooks are managed by [Lefthook](https://github.com/evilmartians/lefthook) — run `just hooks` after cloning.

See [CONTRIBUTING.md](CONTRIBUTING.md) for development guidelines, [CHANGELOG.md](CHANGELOG.md) for what has changed, and [SECURITY.md](SECURITY.md) for reporting a vulnerability.

## Built with Claude Code

This project is built and maintained with the help of [Claude Code](https://claude.ai/code), Anthropic's AI coding assistant.

## License

[MIT](LICENSE)
