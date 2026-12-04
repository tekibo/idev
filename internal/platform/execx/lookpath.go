package execx

import "os/exec"

// LookPath resolves a host command without running it.
func LookPath(name string) (string, error) {
	return exec.LookPath(name)
}
