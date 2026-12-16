package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Two targets resolving to the same file silently overwrote each other
// (two certificates without explicit names both default to tls.crt / tls.key).
func TestDuplicateFileTargetsRejected(t *testing.T) {
	p := filepath.Join(t.TempDir(), "inject.yaml")
	spec := `secrets:
  - {path: /pki/api, type: certificate, env: API_CERT}
  - {path: /pki/db,  type: certificate, env: DB_CERT}
`
	if err := os.WriteFile(p, []byte(spec), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadSpec(p); err == nil || !strings.Contains(err.Error(), "tls.crt") {
		t.Fatalf("duplicate tls.crt targets accepted (err=%v)", err)
	}
}
