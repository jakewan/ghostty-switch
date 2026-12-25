package reload

import (
	"errors"
	"testing"
)

// processes is a fake process table. A process missing from it cannot be looked
// up.
type processes map[int]Process

func (p processes) lookup(pid int) (Process, error) {
	process, ok := p[pid]
	if !ok {
		return Process{}, errors.New("no such process")
	}
	return process, nil
}

func TestRequestTarget(t *testing.T) {
	tests := []struct {
		name      string
		processes processes
		want      int // 0 means nothing may be signaled
	}{
		{
			name: "Ghostty above a shell and login",
			processes: processes{
				30: {Parent: 20, Name: "zsh"},
				20: {Parent: 10, Name: "login"},
				10: {Parent: 1, Name: "ghostty"},
			},
			want: 10,
		},
		{
			name:      "Ghostty as the direct parent",
			processes: processes{30: {Parent: 1, Name: "ghostty"}},
			want:      30,
		},
		{
			name: "nearest of two",
			processes: processes{
				30: {Parent: 20, Name: "zsh"},
				20: {Parent: 10, Name: "ghostty"},
				10: {Parent: 1, Name: "ghostty"},
			},
			want: 20,
		},
		{
			name: "no Ghostty above, as under a tmux server",
			processes: processes{
				30: {Parent: 20, Name: "zsh"},
				20: {Parent: 1, Name: "tmux"},
			},
		},
		{
			name: "name that only contains ghostty",
			processes: processes{
				30: {Parent: 1, Name: "ghostty-switch"},
			},
		},
		{
			name:      "lookup fails partway",
			processes: processes{30: {Parent: 20, Name: "zsh"}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var signaled []int
			err := Request(Options{
				Program: "ghostty",
				Version: "1.4.0",
				Parent:  30,
				Lookup:  tt.processes.lookup,
				Signal: func(pid int) error {
					signaled = append(signaled, pid)
					return nil
				},
			})

			if tt.want == 0 {
				if err == nil {
					t.Error("expected an error")
				}
				if len(signaled) != 0 {
					t.Errorf("signaled %v, want none", signaled)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if len(signaled) != 1 || signaled[0] != tt.want {
				t.Errorf("signaled %v, want only %d", signaled, tt.want)
			}
		})
	}
}

func TestRequestOnlySignalsSupportedVersions(t *testing.T) {
	tests := []struct {
		program string
		version string
		want    bool
	}{
		{"ghostty", "1.2.0", true},
		{"ghostty", "1.2.3", true},
		{"ghostty", "1.10.0", true},
		{"ghostty", "2.0.0", true},
		{"ghostty", "1.3.0-main+abc1234", true},
		{"ghostty", "1.2.0+abc1234", true},
		{"ghostty", "1.2.0-main+abc1234", false},
		{"ghostty", "1.1.3", false},
		{"ghostty", "0.9.0", false},
		{"ghostty", "", false},
		{"ghostty", "1.2", false},
		{"ghostty", "1.2.0.1", false},
		{"ghostty", "tip", false},
		{"ghostty", "-1.2.0", false},
		{"ghostty", "1.-3.0", false},
		{"ghostty", "01.2.0", false},
		{"ghostty", "1.02.0", false},
		{"ghostty", "1.3.00", false},
		{"ghostty", "1.2.0+", false},
		{"ghostty", "1.3.0-", false},
		{"ghostty", "1.3.0-+abc1234", false},
		{"ghostty", "1.3.0+abc+def", false},
		{"ghostty", "1.3.0-main..1", false},
		{"ghostty", "1.3.0 ", false},
		{"ghostty", "1.3.0\n", false},
		{"ghostty", "v1.3.0", false},
		{"ghostty", "1.3.0-main.01", false},
		{"ghostty", "1.3", false},
		{"ghostty", "2", false},
		{"tmux", "3.5.0", false},
		{"", "1.4.0", false},
	}

	for _, tt := range tests {
		t.Run(tt.program+" "+tt.version, func(t *testing.T) {
			signaled := false
			err := Request(Options{
				Program: tt.program,
				Version: tt.version,
				Parent:  30,
				Lookup:  processes{30: {Parent: 1, Name: "ghostty"}}.lookup,
				Signal: func(int) error {
					signaled = true
					return nil
				},
			})
			if signaled != tt.want {
				t.Errorf("signaled = %v, want %v", signaled, tt.want)
			}
			if (err == nil) != tt.want {
				t.Errorf("err = %v, want success = %v", err, tt.want)
			}
		})
	}
}

func TestRequestReportsSignalFailure(t *testing.T) {
	failure := errors.New("not permitted")
	err := Request(Options{
		Program: "ghostty",
		Version: "1.4.0",
		Parent:  30,
		Lookup:  processes{30: {Parent: 1, Name: "ghostty"}}.lookup,
		Signal:  func(int) error { return failure },
	})
	if !errors.Is(err, failure) {
		t.Errorf("err = %v, want it to wrap %v", err, failure)
	}
}

func TestParseProcess(t *testing.T) {
	tests := []struct {
		name    string
		output  string
		want    Process
		wantErr bool
	}{
		{"macOS app path", "    1 /Applications/Ghostty.app/Contents/MacOS/ghostty\n", Process{Parent: 1, Name: "ghostty"}, false},
		{"path with spaces", "    1 /Users/me/My Apps/Ghostty.app/Contents/MacOS/ghostty\n", Process{Parent: 1, Name: "ghostty"}, false},
		{"Linux name", "   1234 ghostty\n", Process{Parent: 1234, Name: "ghostty"}, false},
		{"login shell", " 1057 -/bin/zsh\n", Process{Parent: 1057, Name: "zsh"}, false},
		{"empty", "", Process{}, true},
		{"no name", " 1057\n", Process{}, true},
		{"parent is not a number", "PPID COMM\n", Process{}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseProcess(tt.output)
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, want error = %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("parseProcess(%q) = %+v, want %+v", tt.output, got, tt.want)
			}
		})
	}
}
