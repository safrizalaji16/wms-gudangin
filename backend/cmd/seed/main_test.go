package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestSeedRefusesProductionBeforeDatabaseAccess(t *testing.T) {
	binary := filepath.Join(t.TempDir(), "seed")
	if out, err := exec.Command("go", "build", "-o", binary, ".").CombinedOutput(); err != nil {
		t.Fatalf("build: %v %s", err, out)
	}
	cmd := exec.Command(binary)
	cmd.Dir = t.TempDir()
	cmd.Env = append(os.Environ(), "APP_ENV=production", "DB_HOST=127.0.0.1", "DB_PORT=1")
	out, err := cmd.CombinedOutput()
	if err == nil || !strings.Contains(string(out), "demo seed is restricted to development or test") {
		t.Fatalf("did not safely refuse production: %v %s", err, out)
	}
}
