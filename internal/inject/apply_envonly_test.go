package inject

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/akeyless-community/akeyless-container-injector/internal/akeyless"
	"github.com/akeyless-community/akeyless-container-injector/internal/config"
)

// An env-only spec must not need secret_dir (default /akeyless/secrets
// cannot be created on macOS or as the image's non-root user).
func TestApplyEnvOnlyDoesNotCreateSecretDir(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "never-created")
	spec := config.Spec{
		SecretDir: dir,
		Secrets:   []config.SecretTarget{{Path: "/app/db-url", Type: config.TypeStatic, Env: "DATABASE_URL"}},
	}
	mats := map[string]akeyless.Material{"/app/db-url": {Path: "/app/db-url", Value: "v", Fingerprint: "f"}}
	res, err := Apply(spec, mats)
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}
	if res.Env["DATABASE_URL"] != "v" {
		t.Fatalf("env not injected: %v", res.Env)
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Fatalf("secret_dir %s was created for an env-only spec", dir)
	}
}
