// Package reload asks the Ghostty that a command is running in to reload its
// config.
//
// Ghostty reloads on SIGUSR2 from version 1.2.0. An earlier version is
// terminated by that signal, along with every terminal in it, so Request sends
// it only when it can tell that the version is new enough.
package reload

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path"
	"strconv"
	"strings"
	"syscall"
)

// processName is the name of Ghostty's executable on macOS and Linux.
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

// supportsSignal reports whether version is 1.2.0 or later. A pre-release of
// 1.2.0 may predate the signal handler, so it does not count.
func supportsSignal(version string) bool {
	version, _, _ = strings.Cut(version, "+")
	release, _, isPreRelease := strings.Cut(version, "-")

	parts := strings.Split(release, ".")
	if len(parts) != 3 {
		return false
	}
	var numbers [3]uint64
	for i, part := range parts {
		n, err := strconv.ParseUint(part, 10, 32)
		if err != nil {
			return false
		}
		numbers[i] = n
	}

	major, minor, patch := numbers[0], numbers[1], numbers[2]
	if major == 1 && minor == 2 && patch == 0 {
		return !isPreRelease
	}
	return major > 1 || major == 1 && minor >= 2
}

// Lookup describes a running process using ps, which macOS and Linux share.
func Lookup(pid int) (Process, error) {
	// -ww stops ps from cutting a long path short of the executable's name.
	out, err := exec.Command("ps", "-ww", "-o", "ppid=", "-o", "comm=", "-p", strconv.Itoa(pid)).Output()
	if err != nil {
		return Process{}, fmt.Errorf("ps: %w", err)
	}
	return parseProcess(string(out))
}

// parseProcess reads a line holding a parent process ID and a command, which is
// a full path on macOS and a bare name on Linux.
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
