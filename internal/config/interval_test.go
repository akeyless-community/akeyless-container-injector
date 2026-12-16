package config

import (
	"os"
	"path/filepath"
	"testing"
)

// interval 0s made time.NewTicker panic inside the poller goroutine; invalid values were
// only noticed at run time.
func TestRefreshIntervalMustBePositive(t *testing.T) {
	for _, iv := range []string{"0s", "-5s", "abc"} {
		p := filepath.Join(t.TempDir(), "inject.yaml")
		spec := "refresh: {interval: " + iv + "}\nsecrets:\n  - {path: /a, env: A}\n"
		if err := os.WriteFile(p, []byte(spec), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := LoadSpec(p); err == nil {
			t.Errorf("interval %q accepted, want error", iv)
		}
	}
}
