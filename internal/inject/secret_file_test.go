package inject

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// Audit finding 3: a user who can write to secret_dir pre-creates "<file>.tmp" world-writable;
// the injector must not write the secret into that attacker-owned file.
func TestWriteSecretFileIgnoresPrecreatedTemp(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX permissions")
	}
	dir := t.TempDir()
	dest := filepath.Join(dir, "db-password")
	planted := dest + ".tmp"
	if err := os.WriteFile(planted, nil, 0o666); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(planted, 0o666); err != nil {
		t.Fatal(err)
	}
	if err := writeSecretFile(dest, "canary-secret"); err != nil {
		t.Fatalf("writeSecretFile: %v", err)
	}
	if b, err := os.ReadFile(planted); err == nil && len(b) != 0 {
		t.Fatalf("secret was written into the pre-created temp file %s", planted)
	}
	fi, err := os.Stat(dest)
	if err != nil {
		t.Fatal(err)
	}
	if got := fi.Mode().Perm(); got != 0o600 {
		t.Fatalf("secret file mode = %o, want 600", got)
	}
}
