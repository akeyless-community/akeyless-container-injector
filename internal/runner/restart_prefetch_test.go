package runner

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
)

// Audit finding 2: on a secret change the supervisor killed the app first and then re-authenticated
// and re-fetched; one gateway error at that moment left the app down for good. The change the poller
// already fetched must be used, so a gateway blip after detection does not take the app down.
func TestRunRestartsWithPrefetchedSecretsWhenGatewayFails(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses sh")
	}
	var mu sync.Mutex
	fetches, failing := 0, false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		if failing {
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(`{"error":"down"}`))
			return
		}
		switch r.URL.Path {
		case "/auth":
			_, _ = w.Write([]byte(`{"token":"t-test"}`))
		case "/get-secret-value":
			fetches++
			v := "v1"
			if fetches > 1 {
				v, failing = "v2", true // serve the rotated value once, then the gateway goes down
			}
			_ = json.NewEncoder(w).Encode(map[string]string{"/app/s": v})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()
	t.Setenv("AKEYLESS_GATEWAY_URL", srv.URL)
	t.Setenv("AKEYLESS_ACCESS_ID", "p-test")
	t.Setenv("AKEYLESS_ACCESS_KEY", "k-test")
	t.Setenv("AKEYLESS_PROFILE", "")
	t.Setenv("AKEYLESS_TOKEN", "")

	dir := t.TempDir()
	spec := filepath.Join(dir, "inject.yaml")
	out := filepath.Join(dir, "seen.txt")
	y := "secret_dir: " + filepath.Join(dir, "s") + "\nrefresh: {interval: 100ms, on_change: restart}\nsecrets:\n  - {path: /app/s, env: MY_SECRET}\n"
	if err := os.WriteFile(spec, []byte(y), 0o600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	err := Run(ctx, spec, []string{"sh", "-c", `echo "$MY_SECRET" >> ` + out + `; sleep 1`})
	if err != nil {
		t.Fatalf("supervisor gave up after a gateway error during restart: %v", err)
	}
	b, _ := os.ReadFile(out)
	if got := strings.TrimSpace(string(b)); got != "v1\nv2" {
		t.Fatalf("app runs = %q, want v1 then v2", got)
	}
}
