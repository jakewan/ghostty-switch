---
paths:
  - "**/*.go"
---

# Go Practices

## Errors

- Wrap with context as errors propagate, using `%w`: `fmt.Errorf("reading override file: %w", err)`.
- Return errors. Only `package main` ends the process.
- Say what was wrong and, where it is not obvious, what to do about it.
- Trim whitespace before checking that a required config value is present.
- `errcheck` runs with `check-blank`, so assigning an error to `_` fails lint. Act on it or return it.
- `govet`'s `shadow` check is on: do not redeclare an outer `err` in an inner scope.

## Output

- What the user asked for goes to stdout. Errors and usage mistakes go to stderr, with a non-zero exit status.
- A command that only prints must fail when its printing fails. Write to an `io.Writer`, check every write, and return the error. Help text is exempt.
- Print settings and profiles in sorted order, so output does not change between runs.
- Canceling a picker is not an error.

## Tests

- Use the standard `testing` package, table-driven where there are several cases.
- Describe what the code does for its caller, not how. Test the command line by building the binary, running it, and checking its output and exit status.
- **Never signal the developer's own Ghostty or write to its files.** Keep every path, the config's `override-file` included, under `t.TempDir()`. Pass `--config`, or replace the command's whole environment with one that sets `HOME`: setting `HOME` alone is not enough, because an inherited `XDG_CONFIG_HOME` wins over it. Keep `TERM_PROGRAM` unset, as `TestMain` in `cmd/ghostty-switch` does, or the program under test will ask the terminal running the tests to reload.
- **Never run the real fzf.** Inject the function, such as `theme.Options.FzfRun`, or put a stub first on `PATH`. Stub `ghostty` on `PATH` too, so a test does not depend on it being installed. For a reload, inject `Lookup` and `Signal` through `reload.Options`, or use the stand-in Ghostty in `cmd/ghostty-switch/main_test.go` together with `stubPs`, which keeps the search from reaching a real Ghostty above the tests.
- Cover errors and edge cases, not only the path that works.
- A guard that has never been seen failing is not yet a guard. Break what it protects, watch the test fail, then restore.

## Documentation

Exported names carry a doc comment that begins with the name. Lint enforces this outside `package main` and tests.
