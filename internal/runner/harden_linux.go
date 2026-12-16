//go:build linux

package runner

import (
	"log"
	"syscall"
)

// hideProcessCredentials marks the injector non-dumpable. The auth variables it strips from the
// child's environment still sit in the injector's own initial environment, which any same-UID
// process (the child) could read from /proc/<pid>/environ or via ptrace. A non-dumpable process
// has root-owned /proc entries and refuses same-UID ptrace. execve resets the flag, so the
// child itself is unaffected.
func hideProcessCredentials() {
	if _, _, errno := syscall.RawSyscall(syscall.SYS_PRCTL, syscall.PR_SET_DUMPABLE, 0, 0); errno != 0 {
		log.Printf("warning: prctl(PR_SET_DUMPABLE, 0): %v", errno)
	}
}
