//go:build !linux

package runner

// hideProcessCredentials is a no-op outside Linux. On macOS same-user processes can read another
// process's environment; prefer --profile there so no key sits in the injector's environment.
func hideProcessCredentials() {}
