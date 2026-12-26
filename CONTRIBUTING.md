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
mise install    # Install Go, golangci-lint, just and lefthook
just hooks      # Install the git hooks
```

`mise.toml` holds the versions and `mise.lock` their checksums. If you change a version, run `mise lock` and commit both files together. `.claude/rules/toolchain-ci-parity.md` lists what else has to move with them.

### Build, Test, Lint

All commands go through [just](https://github.com/casey/just):

```bash
just build              # Build binary to bin/
just test               # Run all tests
just test-race          # Run all tests under the race detector, as CI does
just lint               # Run golangci-lint, which also checks formatting
just fmt                # Format the code
just tidy-check         # Fail if go.mod or go.sum is not tidy
just vuln               # Scan for known vulnerabilities
just toolchain-outdated # Report tools with newer versions
just install            # Install to ~/.local/bin
```

Run `just` on its own for the full list.

### Testing Approach

The project uses BDD-style/outside-in TDD:

- Write failing tests before production code
- For CLI changes, write integration tests that invoke the built binary and assert on output and exit codes
- Tests use the standard `testing` package — no external test frameworks
- Use table-driven tests for multiple scenarios
- Tests must never signal your own Ghostty or write to its files

## Pull Requests

- Keep PRs small and focused — each PR should serve a single purpose
- PRs are squash-merged, so commit history within a branch doesn't need to be pristine
- Give the PR a [Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/) title, such as `fix(config): …`. If the PR has a single commit, title that commit the same way, because GitHub then suggests the commit's title for `main`

`main` accepts changes only through a PR, for everyone. To merge, GitHub requires:

- **Signed commits.** GitHub's guide to [commit signature verification](https://docs.github.com/en/authentication/managing-commit-signature-verification) covers the setup.
- **Passing checks:** lint, and the tests on Linux and macOS. The vulnerability scan also runs, but doesn't block merging.
- **An up-to-date branch.** If `main` has moved on, merge it into your branch. This project doesn't rebase pushed branches.

### Changelog

A change that users can see needs an entry in [CHANGELOG.md](CHANGELOG.md), under "Unreleased". That covers commands, flags, output, exit status, the config format, and what is written to the override file or sent to Ghostty. A dependency update that fixes a vulnerability reachable from this program needs one too. Refactors, tests, tooling, CI and documentation need none.

Write it for someone using the tool, and end it with the PR number, as `(#N)`. A fix to something already on `main` gets its own entry, because people build from `main`.

## Coming Back After a Break

Some of the automation stops by itself when the repository is quiet. After a few months away, check:

1. **Is the weekly vulnerability scan still running?** GitHub [disables scheduled workflows](https://docs.github.com/en/actions/reference/workflows-and-actions/events-that-trigger-workflows#schedule) in a public repository after 60 days without activity. `gh workflow list --all` shows the state of each one, `gh workflow enable vuln.yml` turns the scan back on, and `gh workflow run vuln.yml` runs it now.
2. **Is Dependabot still opening PRs?** It [pauses](https://docs.github.com/en/code-security/reference/supply-chain-security/troubleshoot-dependabot/dependabot-updates-stopped) when one of its PRs has been open for more than 90 days and nobody has acted on its work in that time. Merging or closing one of its PRs starts it again.
3. **Are the tools out of date?** Run `just toolchain-outdated`. Nothing watches the versions of Go, just, golangci-lint and lefthook automatically.

A failed scan often means Go itself needs updating, since the scan covers the standard library too.
