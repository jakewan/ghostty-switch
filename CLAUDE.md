# AI Collaboration Guide for ghostty-switch

## Project Overview

**ghostty-switch** is a Go CLI tool for interactively switching Ghostty terminal settings — themes, fonts, and named profiles — via an override file that Ghostty reloads on request.

**Purpose:** Enable quick, interactive switching between Ghostty visual configurations (themes, font combos, full profiles) without manually editing config files. Settings are written to an ephemeral override file, and Ghostty is then asked to reload.

**Architecture:**

```
config (YAML parsing/validation, XDG paths)
  -> overrides (read/write/merge Ghostty override file)
    -> profile / theme / font (subcommand logic)
      -> main (CLI entry point, subcommand dispatch)
        -> reload (ask the surrounding Ghostty to reload)
```

**Key Components:**

- **internal/config:** YAML config schema (profiles, fonts, curated themes path, override file path), loading, validation
- **internal/overrides:** Read/write/merge the Ghostty key=value override file
- **internal/profile:** Apply named profiles, list available profiles
- **internal/theme:** fzf-based theme browsing (curated shortlist or all via `ghostty +list-themes`), and finding the current theme to show with it (`ghostty +show-config`, else the override file)
- **internal/font:** fzf-based font combo browsing from config-defined entries
- **internal/reload:** Find the Ghostty the command runs in and signal it to reload, only when the environment names a version known to handle the signal
- **cmd/ghostty-switch:** CLI entry point with subcommands: profile, theme, font, current, reset

## CLI Interface

```
ghostty-switch profile <name>       # Apply a named profile
ghostty-switch profile --list       # List available profiles
ghostty-switch theme [--all]        # Interactive theme picker (fzf)
ghostty-switch font                 # Interactive font picker (fzf)
ghostty-switch current              # Show current override file contents
ghostty-switch reset                # Clear all overrides
```

## Development Approach

### BDD-Style/Outside-In TDD (REQUIRED)

Write failing tests before production code. Start with behavior specs that capture user-facing value, then drive implementation from outside-in. For CLI changes, write integration tests (build binary, invoke via `exec.Command`, assert on output and exit code) that define the expected behavior first, then make them pass with the minimal implementation.

### Commands

```bash
just build              # Build binary to bin/
just test-race          # Run all tests under the race detector, as CI does
just lint               # Run golangci-lint, which also checks formatting
just fmt                # Format the code
just tidy-check         # Fail if go.mod or go.sum is not tidy
just vuln               # Scan for known vulnerabilities
just toolchain-outdated # Report tools with newer versions
just hooks              # Install the git hooks
```

`just install` replaces the copy in `~/.local/bin` that the developer uses, so don't run it to test a change.

### Conventions

The rules in `.claude/rules/` cover pull requests, commits, the changelog, comments, Go code and tests, tool versions, and keeping personal details out of this public repository. Some load only with the files they apply to.

A change that users can see needs an entry in `CHANGELOG.md`.

## Development Environment

**Tools managed by mise**, each pinned to an exact version in `mise.toml`:

- Go
- golangci-lint
- just
- lefthook

## Key Design Decisions

- **fzf as subprocess:** Interactive selection via `os/exec`, not a TUI library
- **Open profile settings:** `map[string]string` — any Ghostty key works without code changes
- **Write-all strategy:** Every write replaces the entire override file to avoid stale settings
- **Standard library `flag`:** No cobra dependency
