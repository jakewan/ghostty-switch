# PR Waste Patterns

(extension point: `pr-waste-patterns`)

What to flag in a pull request's added lines, besides conflict markers:

- **Commented-out code:** three or more consecutive lines of it. Comments that explain are not waste.
- **Leftover debug printing,** and `// DEBUG` comments. This is a command-line tool, so `fmt.Print*` is normal where it prints a result the user asked for or an error. Flag printing that serves only whoever was developing.
- **`TODO`, `FIXME` and `HACK`:** call them out so the reviewer can decide whether each needs an issue. They do not block.
- **Real details in fixtures or sample configs,** as `.claude/rules/no-personal-details.md` describes.

These are candidates for a reviewer to judge, not a gate.
