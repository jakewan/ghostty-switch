package fzf

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// RunFunc is the type for the fzf execution function, allowing injection
// in tests.
type RunFunc func(items []string, prompt string) (string, error)

// Run pipes items into fzf with the given prompt and returns the selected
// item. Returns empty string and nil error if the user cancelled.
func Run(items []string, prompt string) (string, error) {
	input := strings.Join(items, "\n")

	cmd := exec.Command("fzf", "--prompt", prompt)
	cmd.Stdin = strings.NewReader(input)
	cmd.Stderr = os.Stderr

	out, err := cmd.Output()
	if err != nil {
		// fzf exits 130 on ESC/Ctrl-C (user cancelled)
		if exitErr, ok := err.(*exec.ExitError); ok && exitErr.ExitCode() == 130 {
			return "", nil
		}
		// fzf exits 1 when no match found
		if exitErr, ok := err.(*exec.ExitError); ok && exitErr.ExitCode() == 1 {
			return "", nil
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
