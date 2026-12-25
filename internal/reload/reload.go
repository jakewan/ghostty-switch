// Package reload asks the Ghostty that a command is running in to reload its
// config.
//
// Ghostty reloads on SIGUSR2 from version 1.2.0. An earlier version is
// terminated by that signal, along with every terminal in it, so Request sends
// it only when the environment names a version that is new enough. That relies on
// the environment coming from the Ghostty that Request finds: nothing here checks
// the version of the running process itself.
package reload

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path"
	"regexp"
	"strconv"
	"strings"
	"syscall"
)

// processName is the name Ghostty runs under. A package that renames the
// executable, as wrapper scripts can, is not found, so it is never signaled.
const processName = "ghostty"

// Process is what a LookupFunc reports about one process.
type Process struct {
	Parent int
	Name   string
}

// LookupFunc describes the process with the given ID, allowing injection in
// tests.
type LookupFunc func(pid int) (Process, error)

// SignalFunc asks the process with the given ID to reload, allowing injection
// in tests.
type SignalFunc func(pid int) error

// Options configures Request.
type Options struct {
	// Program and Version are the TERM_PROGRAM and TERM_PROGRAM_VERSION that
	// Ghostty sets for the commands it runs.
	Program string
	Version string
	// Parent is the process ID at which to start looking for Ghostty.
	Parent int
	Lookup LookupFunc
	Signal SignalFunc
}

// Request asks the nearest Ghostty at or above opts.Parent to reload. A nil
// error means the request was sent, not that Ghostty acted on it. On any error,
// nothing was reloaded.
func Request(opts Options) error {
	if opts.Program != "ghostty" {
		return errors.New("not running in Ghostty")
	}
	if !supportsSignal(opts.Version) {
		return fmt.Errorf("version %q of Ghostty is not known to reload on a signal", opts.Version)
	}

	for pid := opts.Parent; pid > 1; {
		process, err := opts.Lookup(pid)
		if err != nil {
			return fmt.Errorf("looking up process %d: %w", pid, err)
		}
		if process.Name == processName {
			if err := opts.Signal(pid); err != nil {
				return fmt.Errorf("signaling Ghostty: %w", err)
			}
			return nil
		}
		pid = process.Parent
	}
	return errors.New("no Ghostty process above this one")
}

// semanticVersion matches the format Ghostty reports its version in, capturing
// the major, minor and patch numbers and any pre-release.
var semanticVersion = regexp.MustCompile(
	`^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)` +
		`(-[0-9A-Za-z-]+(?:\.[0-9A-Za-z-]+)*)?` +
		`(?:\+[0-9A-Za-z-]+(?:\.[0-9A-Za-z-]+)*)?$`)

// supportsSignal reports whether version is 1.2.0 or later. A pre-release of
// 1.2.0 may predate the signal handler, so it does not count.
func supportsSignal(version string) bool {
	match := semanticVersion.FindStringSubmatch(version)
	if match == nil {
		return false
	}
	var numbers [3]uint64
	for i := range numbers {
		n, err := strconv.ParseUint(match[i+1], 10, 32)
		if err != nil {
			return false
		}
		numbers[i] = n
	}

	major, minor, patch := numbers[0], numbers[1], numbers[2]
	if major == 1 && minor == 2 && patch == 0 {
		return match[4] == ""
	}
	return major > 1 || major == 1 && minor >= 2
}

// Lookup describes a running process using ps, which macOS and Linux share.
func Lookup(pid int) (Process, error) {
	out, err := exec.Command("ps", "-o", "ppid=", "-o", "comm=", "-p", strconv.Itoa(pid)).Output()
	if err != nil {
		return Process{}, fmt.Errorf("ps: %w", err)
	}
	return parseProcess(string(out))
}

// parseProcess reads a line holding a parent process ID and a command, which is
// usually a full path on macOS and is a bare name on Linux.
func parseProcess(output string) (Process, error) {
	parent, command, found := strings.Cut(strings.TrimSpace(output), " ")
	if !found {
		return Process{}, fmt.Errorf("unexpected ps output %q", output)
	}
	id, err := strconv.Atoi(parent)
	if err != nil {
		return Process{}, fmt.Errorf("unexpected ps output %q", output)
	}
	return Process{Parent: id, Name: path.Base(strings.TrimSpace(command))}, nil
}

// Signal sends the signal that Ghostty reloads on.
func Signal(pid int) error {
	process, err := os.FindProcess(pid)
	if err != nil {
		return err
	}
	return process.Signal(syscall.SIGUSR2)
}
