package runner

import (
	"strings"
	"testing"
)

func TestSanitizedChildEnv(t *testing.T) {
	base := []string{
		"PATH=/usr/bin",
		"AKEYLESS_ACCESS_KEY=secret-access-key",
		"AKEYLESS_TOKEN=t-12345",
		"AKEYLESS_UID_TOKEN=u-12345",
		"AKEYLESS_UID_TOKEN_FILE=/tmp/uid",
		"APP_ENV=dev",
	}
	injected := map[string]string{
		"DATABASE_URL": "postgres://localhost/app",
		"APP_ENV":      "staging",
	}

	got := sanitizedChildEnv(base, injected)
	envMap := make(map[string]string, len(got))
	for _, kv := range got {
		k, v, ok := strings.Cut(kv, "=")
		if !ok {
			t.Fatalf("malformed env entry: %q", kv)
		}
		envMap[k] = v
	}

	for _, stripped := range []string{"AKEYLESS_ACCESS_KEY", "AKEYLESS_TOKEN", "AKEYLESS_UID_TOKEN", "AKEYLESS_UID_TOKEN_FILE"} {
		if _, exists := envMap[stripped]; exists {
			t.Errorf("expected %s to be stripped from child env", stripped)
		}
	}
	if envMap["PATH"] != "/usr/bin" {
		t.Errorf("expected PATH to be preserved, got %q", envMap["PATH"])
	}
	if envMap["DATABASE_URL"] != "postgres://localhost/app" {
		t.Errorf("expected DATABASE_URL to be injected, got %q", envMap["DATABASE_URL"])
	}
	if envMap["APP_ENV"] != "staging" {
		t.Errorf("expected APP_ENV to be overridden by injected secret, got %q", envMap["APP_ENV"])
	}
}
