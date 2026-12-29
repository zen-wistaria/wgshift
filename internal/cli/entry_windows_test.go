//go:build windows

package cli

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"golang.org/x/sys/windows"
)

// FR-014: non-admin Windows commands relaunch elevated with the hold marker.
func TestRunEntry_ElevatesAdminCommand_FR014(t *testing.T) {
	orig := launchElevated
	defer func() { launchElevated = orig }()
	var gotArgs []string
	gotWait := false
	launchElevated = func(args []string, wait bool) (int, error) {
		gotArgs = append([]string(nil), args...)
		gotWait = wait
		return 7, nil
	}
	var stdout, stderr bytes.Buffer
	code := runEntry([]string{"--data-dir", "C:\\data", "status"}, &stdout, &stderr, runOptions{
		isAdmin: func() bool { return false },
	})
	if code != 7 {
		t.Fatalf("code = %d, want child exit code 7", code)
	}
	want := []string{"--data-dir", "C:\\data", "status", elevatedHoldArg}
	if strings.Join(gotArgs, "|") != strings.Join(want, "|") {
		t.Fatalf("elevated args = %q, want %q", gotArgs, want)
	}
	if !gotWait {
		t.Fatalf("one-shot elevated child must be waited for")
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", stderr.String())
	}
}

// FR-014: help/version and usage errors do not trigger UAC.
func TestRunEntry_NoElevationForHelpVersion_FR014(t *testing.T) {
	orig := launchElevated
	defer func() { launchElevated = orig }()
	launchElevated = func(args []string, wait bool) (int, error) {
		t.Fatalf("launchElevated called for %q", args)
		return 0, nil
	}
	for _, args := range [][]string{{"version"}, {"about"}, {"help"}, {"bogus"}} {
		var stdout, stderr bytes.Buffer
		_ = runEntry(args, &stdout, &stderr, runOptions{
			isAdmin: func() bool { return false },
		})
	}
}

// FR-014: a cancelled UAC prompt is a permission_denied operational error.
func TestRunEntry_ElevationCancelled_FR014(t *testing.T) {
	orig := launchElevated
	defer func() { launchElevated = orig }()
	launchElevated = func(args []string, wait bool) (int, error) {
		return 0, windows.ERROR_CANCELLED
	}
	var stdout, stderr bytes.Buffer
	code := runEntry([]string{"start"}, &stdout, &stderr, runOptions{
		isAdmin: func() bool { return false },
	})
	if code != 1 {
		t.Fatalf("code = %d, want 1", code)
	}
	if !strings.Contains(stderr.String(), "error[permission_denied]: administrator elevation was cancelled") {
		t.Fatalf("stderr = %q", stderr.String())
	}

	launchElevated = func(args []string, wait bool) (int, error) {
		return 0, errors.New("shell failure")
	}
	stderr.Reset()
	code = runEntry([]string{"start"}, &stdout, &stderr, runOptions{
		isAdmin: func() bool { return false },
	})
	if code != 1 || !strings.Contains(stderr.String(), "administrator elevation failed: shell failure") {
		t.Fatalf("failure code = %d, stderr = %q", code, stderr.String())
	}
}

// FR-014: the internal hold marker is stripped before command dispatch.
func TestRunEntry_StripsHoldMarker_FR014(t *testing.T) {
	orig := launchElevated
	defer func() { launchElevated = orig }()
	launchElevated = func(args []string, wait bool) (int, error) {
		t.Fatalf("launchElevated called for hold child: %q", args)
		return 0, nil
	}
	var stdout, stderr bytes.Buffer
	code := runEntry([]string{"version", elevatedHoldArg}, &stdout, &stderr, runOptions{
		isAdmin:    func() bool { return true },
		stdinIsTTY: func() bool { return false },
	})
	if code != 0 || !strings.Contains(stdout.String(), "wgshift "+Version) {
		t.Fatalf("code = %d, stdout = %q, stderr = %q", code, stdout.String(), stderr.String())
	}
}
