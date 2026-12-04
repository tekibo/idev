package cli

import (
	"fmt"
	"os"

	"github.com/tekibo/idev/internal/manager"
)

// rootGate stops commands that need the private root when an explicit
// IDEV_HOME is absent. Read-only diagnostics, help, version, system and setup
// stay reachable: setup owns the fresh-root and auth checks.
func rootGate(args []string) (int, bool) {
	if len(args) == 0 || hasHelp(args) || exemptRootCommand(args[0]) {
		return 0, false
	}
	if err := manager.RequireRoot(); err != nil {
		fmt.Fprintf(os.Stderr, "idev %s: %v\n", args[0], err)
		return 1, true
	}
	return 0, false
}

func exemptRootCommand(command string) bool {
	switch command {
	case "version", "-v", "--version", "doctor", "system", "setup":
		return true
	default:
		return false
	}
}
