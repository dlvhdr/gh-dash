package main

import (
	"os/exec"
	"path/filepath"
	"testing"

	"getsteep.dev/steep"
)

func TestSmoke(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "gh-dash")
	if out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}

	h := steep.NewExecHarness(t, exec.Command(bin))
	h.Wait("DASH")
	h.Wait("donate").Key("q")
	if status := h.ExitStatus(); status != 0 {
		t.Errorf("exit status = %d", status)
	}
}
