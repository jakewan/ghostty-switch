# PR and Commit Conventions

## PR Descriptions

(extension point: `pr-description-format`)

- **Overview** first: what the change accomplishes and why.
- **How it works**, only for mechanics a reviewer cannot see in the diff.
- **Issue references**, with the closing keyword repeated for each issue (`Closes #1, closes #2`).

Do not list the diff file by file, narrate how the change was drafted, add headers with nothing under them, or hard-wrap prose.

## Commit Messages

(extension point: `squash-commit-format`)

Conventional Commits, `type(scope): subject`, with type `feat`, `fix`, `refactor`, `docs`, `build`, `ci`, `test` or `chore`. A squash subject ends with the pull request as `(#N)`.

The scope is the `internal/` package a change centers on, `cli` for `cmd/ghostty-switch`, or `readme`, `rules`, `dx` (recipes and hooks) or `deps`. Leave it out where the type already says it, as with `ci` and `build`.

The body says why, in proportion to the change. Do not restate the diff or narrate the drafting.

## Changelog

(extension point: `changelog-convention`)

`CHANGELOG.md` follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and is written by hand in the pull request making the change.

- **Needs an entry:** a change a user can see, in commands, flags, output, exit status, the config format, or what is written to the override file or sent to Ghostty. So does a dependency update that fixes a vulnerability reachable from this program, under `Security`.
- **Needs none:** refactors, tests, tooling (the pinned Go version included), CI, documentation and agent rules.
- **Form:** under `## [Unreleased]`, in the matching category, in present tense, ending with the pull request as `(#N)`. Use the issue number until the pull request exists, then replace it.
- **A fix to something already on `main` gets its own entry,** even though nothing has been released, because people build from `main`. Within one pull request, amend the entry instead.
- **Say what to do** when a change needs action from the user, such as moving a file.

`CONTRIBUTING.md` summarizes this for contributors. Change both together.

## Branch Freshness

(extension point: `freshness-response-policy`)

GitHub refuses to merge a branch that is behind `main`. However small the gap, merge `main` into the branch and let the checks run again. Never rebase a pushed branch.

A Dependabot branch that only Dependabot has pushed to is the exception. Have Dependabot refresh it, with an `@dependabot rebase` comment the maintainer has agreed to, since a commit pushed there makes the branch ours to keep up to date.

## Review Findings: Fix or Defer

(extension point: `code-audit-practice`)

Fix a finding in place when it is small and within the pull request's purpose. Otherwise propose an issue for it.
