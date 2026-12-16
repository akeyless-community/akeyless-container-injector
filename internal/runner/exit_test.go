package runner

import (
	"errors"
	"os/exec"
	"runtime"
	"testing"
)

func TestExitStatusPropagatesChildCode(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses sh")
	}
	err := exitStatus(exec.Command("sh", "-c", "exit 3").Run())
	var ee *ExitError
	if !errors.As(err, &ee) || ee.Code != 3 {
		t.Fatalf("exitStatus = %v, want ExitError{3}", err)
	}
	if exitStatus(nil) != nil {
		t.Fatal("exitStatus(nil) != nil")
	}
}
