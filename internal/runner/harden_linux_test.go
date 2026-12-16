//go:build linux

package runner

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

// Audit finding 1: the child must not be able to read the injector's environment from /proc.
// Runs in a re-executed helper process so the test binary itself stays dumpable.
func TestChildCannotReadInjectorEnviron(t *testing.T) {
	if os.Getenv("AUDIT_HELPER") == "1" {
		hideProcessCredentials()
		cmd := exec.Command("cat", "/proc/"+strings.TrimSpace(itoa(os.Getpid()))+"/environ")
		cmd.Env = sanitizedChildEnv(os.Environ(), nil)
		out, _ := cmd.CombinedOutput()
		if strings.Contains(string(out), "canary-access-key") {
			os.Exit(3)
		}
		os.Exit(0)
	}
	if os.Geteuid() == 0 {
		t.Skip("root can read any /proc entry; run as a normal user")
	}
	cmd := exec.Command(os.Args[0], "-test.run=TestChildCannotReadInjectorEnviron")
	cmd.Env = append(os.Environ(), "AUDIT_HELPER=1", "AKEYLESS_ACCESS_KEY=canary-access-key")
	if err := cmd.Run(); err != nil {
		t.Fatalf("child read the stripped access key from the injector's /proc environ: %v", err)
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b []byte
	for ; n > 0; n /= 10 {
		b = append([]byte{byte('0' + n%10)}, b...)
	}
	return string(b)
}
