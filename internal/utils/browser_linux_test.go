package utils

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// TestOpenInBrowserIsSilentAndDoesNotBlock simulates a browser launcher that
// writes to stdout/stderr and leaves a long-lived child (like Chrome does)
// holding those file descriptors. Nothing should reach our stdout/stderr, and
// OpenInBrowser should return as soon as the launcher itself exits. See #942.
func TestOpenInBrowserIsSilentAndDoesNotBlock(t *testing.T) {
	bin := t.TempDir()
	pidFile := filepath.Join(bin, "child.pid")
	script := "#!/bin/sh\n" +
		"echo 'Opening in existing browser session.'\n" +
		"echo 'ERROR: Broken pipe (32)' >&2\n" +
		"sleep 30 &\n" +
		"echo $! > " + pidFile + "\n"
	t.Cleanup(func() {
		if b, err := os.ReadFile(pidFile); err == nil {
			if pid, err := strconv.Atoi(strings.TrimSpace(string(b))); err == nil {
				_ = syscall.Kill(pid, syscall.SIGKILL)
			}
		}
	})
	if err := os.WriteFile(filepath.Join(bin, "xdg-open"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+":/usr/bin:/bin")
	t.Setenv("BROWSER", "")
	t.Setenv("GH_BROWSER", "")
	t.Setenv("GH_CONFIG_DIR", t.TempDir())

	// Capture anything written to the process's real stdout/stderr fds, which
	// is what a child process would inherit and scribble over the TUI with.
	out, err := os.CreateTemp(t.TempDir(), "out")
	if err != nil {
		t.Fatal(err)
	}
	for _, fd := range []int{1, 2} {
		saved, err := syscall.Dup(fd)
		if err != nil {
			t.Fatal(err)
		}
		if err := syscall.Dup3(int(out.Fd()), fd, 0); err != nil {
			t.Fatal(err)
		}
		defer func() { _ = syscall.Dup3(saved, fd, 0); _ = syscall.Close(saved) }()
	}

	start := time.Now()
	if err := OpenInBrowser("https://github.com/dlvhdr/gh-dash"); err != nil {
		t.Fatalf("OpenInBrowser: %v", err)
	}
	if d := time.Since(start); d > 5*time.Second {
		t.Fatalf("OpenInBrowser blocked on the browser's child process for %s", d)
	}

	got, _ := os.ReadFile(out.Name())
	if len(got) != 0 {
		t.Fatalf("expected no output to leak, got %q", got)
	}
}
