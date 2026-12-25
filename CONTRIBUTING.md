# Contributing to ghostty-switch

## Issues

This project uses **problem-framed issues**. All issues go through a structured template that asks you to describe:

- **The problem** you're experiencing
- **Current behavior** — what happens today
- **Desired behavior** — what you'd expect instead
- **Why it matters** — the impact on your workflow

Focus on describing the problem clearly. Solution ideas are welcome as supplementary context, but the issue should stand on the strength of the problem description alone.

## Scope

ghostty-switch is a single-purpose CLI tool for interactively switching Ghostty terminal settings — themes, fonts, and named profiles — via an override file that Ghostty reloads on request.

Contributions should stay within this focused scope. If you're unsure whether something fits, open an issue describing the problem first.

## Development

### Setup

Tool versions are managed by [mise](https://mise.jdx.dev/). After cloning:

```bash
mise install        # Install Go, golangci-lint, just, lefthook
lefthook install    # Install git hooks
```

### Build, Test, Lint

All commands go through [just](https://github.com/casey/just):

```bash
just build    # Build binary to bin/
just test     # Run all tests
just lint     # Run golangci-lint
```

### Testing Approach

The project uses BDD/outside-in TDD:

- Write failing tests before production code
- For CLI changes, write integration tests that invoke the built binary and assert on output and exit codes
- Tests use the standard `testing` package — no external test frameworks
- Use table-driven tests for multiple scenarios

## Pull Requests

- Keep PRs small and focused — each PR should serve a single purpose
- PRs are squash-merged, so commit history within a branch doesn't need to be pristine
