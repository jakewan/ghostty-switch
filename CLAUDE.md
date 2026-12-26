# AI Collaboration Guide for ghostty-switch

## Project Overview

**ghostty-switch** is a Go CLI tool for interactively switching Ghostty terminal settings — themes, fonts, and named profiles — via an override file that Ghostty reloads on request.

**Ikigai (Purpose):** Enable quick, interactive switching between Ghostty visual configurations (themes, font combos, full profiles) without manually editing config files. Settings are written to an ephemeral override file, and Ghostty is then asked to reload.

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
- **internal/theme:** fzf-based theme browsing (curated shortlist or all via `ghostty +list-themes`)
- **internal/font:** fzf-based font combo browsing from config-defined entries
- **internal/reload:** Find the Ghostty the command runs in and signal it to reload, only when its version is known to handle the signal
- **cmd/ghostty-switch:** CLI entry point with subcommands: profile, theme, font, current

## CLI Interface

```
ghostty-switch profile <name>       # Apply a named profile
ghostty-switch profile --list       # List available profiles
ghostty-switch theme [--all]        # Interactive theme picker (fzf)
ghostty-switch font                 # Interactive font picker (fzf)
ghostty-switch current              # Show current override file contents
```

## Development Approach

### BDD-Style/Outside-In TDD (REQUIRED)

Write failing tests before production code. Start with behavior specs that capture user-facing value, then drive implementation from outside-in. For CLI changes, write integration tests (build binary, invoke via `exec.Command`, assert on output and exit code) that define the expected behavior first, then make them pass with the minimal implementation.

### Testing Conventions

- Table-driven tests for multiple scenarios
- Inject exec functions for fzf/ghostty subprocess testing (don't spawn real fzf in tests)
- Use standard `testing` package

### Build, Test, Lint

```bash
just build      # Build binary to bin/
just test       # Run all tests
just lint       # Run golangci-lint
just install    # Install to ~/.local/bin
```

### Git Hooks (Lefthook)

```bash
lefthook install
```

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
