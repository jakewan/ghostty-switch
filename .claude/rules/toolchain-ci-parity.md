---
paths:
  - "mise.toml"
  - "mise.lock"
  - "go.mod"
  - "lefthook.yml"
  - ".golangci.yml"
  - "justfile"
  - ".github/workflows/*.yml"
---

# Toolchain and CI Parity

Local development and CI must run the same versions and the same checks, or a change passes in one and fails in the other. CI installs neither mise nor just, so nothing but review catches these files drifting apart.

- **Go** is pinned in `mise.toml` for development and in the `go` line of `go.mod` for CI. Move both together, to the same patch version, with the version `README.md` names. `govulncheck` judges the standard library of whichever Go runs it, so the two also decide what a scan reports.
- **golangci-lint** is pinned in `mise.toml` and in the `version:` input in `ci.yml`, there with a leading `v`. Dependabot updates the action but not that input.
- **Run `just lint` after moving Go, a patch release included.** golangci-lint can be too old to read a newer Go's compiled packages, and then lint is the only check that fails.
- **`mise.lock` moves with every pin in `mise.toml`.** Run `mise lock` after a change, not only an install, which has been seen to drop recorded checksums (mise 2026.7.7). Read the diff.
- **Checks are written out more than once.** `ci.yml` repeats the commands of the `verify`, `tidy-check`, `test-race` and `lint` recipes, `vuln.yml` repeats `vuln`, and `lefthook.yml` repeats `test-race`, `lint` and `fmt`. `ci.yml` and `lefthook.yml` also share a build of every package. Change them together.
- **Renaming a CI job, or changing its `os` matrix, blocks merging.** The rules on `main` require the `ci.yml` checks by name, and the matrix value is part of the name, so after such a change every pull request waits for a check that never reports. The repository's owner has to change the rule at the same time.
- **A `govulncheck` update can change the program.** It is a tool dependency in `go.mod`, and it shares modules with the program, such as `golang.org/x/mod`. Check `go list -deps ./cmd/ghostty-switch` before calling such an update tooling only.
