package execx

import (
	"errors"
	"os/exec"
)

// Runner runs external commands.
type Runner interface {
	Run(Command) error
	Output(Command) ([]byte, error)
}

// ExitCode returns the process exit code, 1 for other errors.
func ExitCode(err error) int {
	if err == nil {
		return 0
	}
	var exitError *exec.ExitError
	if errors.As(err, &exitError) {
		return exitError.ExitCode()
	}
	return 1
}
