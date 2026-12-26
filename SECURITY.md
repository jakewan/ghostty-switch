# Security Policy

## Reporting a vulnerability

Please report security issues privately through GitHub's [private vulnerability reporting](https://docs.github.com/en/code-security/security-advisories/guidance-on-reporting-and-writing-information-about-vulnerabilities/privately-reporting-a-security-vulnerability) on this repository's **Security** tab, rather than opening a public issue.

If that route is unavailable to you, open a regular issue saying only that you have a security report and how to reach you, with no details, and you'll get a private channel back.

Include what you did, what happened and what you expected. Please allow time for a fix before disclosing publicly.

## Supported versions

ghostty-switch has no releases yet, so the supported version is the current `main` branch. Fixes land there.

## What it touches

ghostty-switch runs with your own permissions, makes no network connections and handles no credentials.

- **Files:** it reads its config file and, if you name one, a file of themes. It reads the file that `override-file` names, and replaces the whole of it on a change, creating the directory if needed.
- **Programs:** it runs `fzf` for the interactive pickers, `ghostty` to list themes and `ps` to find the Ghostty it runs in. It uses the first of each on your `PATH`.
- **Signals:** after a change it sends `SIGUSR2` to the nearest process above it named `ghostty`, and only when the terminal reports a version known to reload on that signal.

**Treat a config file from someone else as you would a script.** A profile can set any Ghostty setting, including `command`, which names a program for Ghostty to run, and `override-file` can name any file you are able to write, whose contents would then be replaced.

## Dependencies and CI

- The **Vulnerability scan** workflow runs [`govulncheck`](https://pkg.go.dev/golang.org/x/vuln/cmd/govulncheck) on pull requests, on pushes to `main` and weekly. It informs review and does not block merging.
- CI checks downloaded Go modules against `go.sum`, and every GitHub Action is pinned to a commit.
- Dependabot proposes updates to Go modules and GitHub Actions weekly. The Go version and the other tools in `mise.toml` are updated by hand.

GitHub [disables scheduled workflows](https://docs.github.com/en/actions/reference/workflows-and-actions/events-that-trigger-workflows#schedule) in a public repository after 60 days without activity. A gap in the weekly scans means they stopped, not that nothing was found.
