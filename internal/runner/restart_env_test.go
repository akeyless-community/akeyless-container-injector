package runner

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// The watch --restart-cmd child must not inherit the injector's auth credentials,
// the same as run-mode children.
func TestRestartCommandDoesNotInheritAuthEnv(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses sh")
	}
	t.Setenv("AKEYLESS_ACCESS_KEY", "canary-access-key")
	t.Setenv("AKEYLESS_TOKEN", "canary-token")
	out := filepath.Join(t.TempDir(), "env.txt")
	if err := runRestartCommand("sh -c env>" + out); err != nil {
		t.Fatalf("runRestartCommand: %v", err)
	}
	b, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"AKEYLESS_ACCESS_KEY=", "AKEYLESS_TOKEN="} {
		if strings.Contains(string(b), k) {
			t.Errorf("restart command inherited %s", strings.TrimSuffix(k, "="))
		}
	}
}
