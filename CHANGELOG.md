# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

There are no releases yet, so a change reaches people when it lands on `main`, and a fix to an earlier change gets its own entry.

## [Unreleased]

### Added

- `ghostty-switch profile <name>` applies a named set of Ghostty settings, `theme` and `font` pick one interactively with fzf, and `current` shows the settings now in the override file. (#2)
- `curated-themes` accepts a list of theme names in the config file, as well as the path of a file that lists them. (#11)
- After a change, ghostty-switch asks the Ghostty it runs in to reload, so most changes show up right away. When it can't tell that this is safe, it prints the shortcut for reloading by hand. (#30)
- `ghostty-switch reset` clears every override, so your own Ghostty config applies again. (#40)
- `theme` shows the current theme in the picker. (#43)

### Changed

- On macOS, the config file is now read from `$XDG_CONFIG_HOME/ghostty-switch/config.yml`, or `~/.config/ghostty-switch/config.yml` when that variable is unset or not an absolute path, as on Linux. A config file in `~/Library/Application Support/ghostty-switch` is no longer found: move it, or name it with `--config`. (#28)
- On Linux, an `XDG_CONFIG_HOME` that is not an absolute path is ignored and `~/.config` used, where it was an error before. (#28)
- When the `--config` value is the name of a command, the error also says how to use a config file with that name: `--config ./reset`, for example. (#41)

### Fixed

- `--config` without a path, or placed directly after the subcommand, reports the mistake instead of failing in a confusing way. (#4, #7)
- Fonts and keybinds in the override file replace the ones in your main Ghostty config instead of being added to them. (#21)
- On macOS, the shortcut printed for reloading by hand uses Cmd, as Ghostty does there, instead of Ctrl. (#29)
- `profile --list` reports an error and exits with status 1 when its output can't be written, instead of reporting success. (#33)
- `current` does the same when its output can't be written. (#36)
- A command given an argument it doesn't use reports an error and changes nothing, instead of ignoring it. This includes `--config` after another argument, as in `profile <name> --config <path>`, which used the default config. Remove any stray arguments from scripts, and quote profile names that contain spaces. (#39)
- `--help` after a command shows the usage text and does nothing else, even with other arguments beside it. `profile <name> --help` used to apply the profile. (#39)
- An empty `--config` value, as a script with an unset variable passes, reports an error instead of using the default config. (#39)
