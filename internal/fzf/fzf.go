package fzf

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// RunFunc is the type for the fzf execution function, allowing injection
// in tests.
type RunFunc func(items []string, prompt, header string) (string, error)

// Run pipes items into fzf with the given prompt and returns the selected
// item. An empty header is left out, so that one the user set in fzf's own
// options still shows. Returns empty string and nil error if the user cancelled.
func Run(items []string, prompt, header string) (string, error) {
	input := strings.Join(items, "\n")

	args := []string{"--prompt", prompt}
	if header != "" {
		args = append(args, "--header", header)
	}
	cmd := exec.Command("fzf", args...)
	cmd.Stdin = strings.NewReader(input)
	cmd.Stderr = os.Stderr

	out, err := cmd.Output()
	if err != nil {
		if exitErr, ok := errors.AsType[*exec.ExitError](err); ok {
			switch exitErr.ExitCode() {
			case 130: // ESC/Ctrl-C (user cancelled)
				return "", nil
			case 1: // no match found
				return "", nil
			}
		}
		return "", fmt.Errorf("fzf: %w", err)
	}

	return strings.TrimSpace(string(out)), nil
}

// RequireBinary checks that fzf is installed and returns an error if not.
func RequireBinary() error {
	_, err := exec.LookPath("fzf")
	if err != nil {
		return fmt.Errorf("fzf is required but not installed")
	}
	return nil
}
