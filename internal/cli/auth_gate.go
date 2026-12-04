package cli

import (
	"fmt"
	"os"

	"github.com/tekibo/idev/internal/manager"
)

// authPreflight is the setup, update and repair auth gate.
func authPreflight(label string, create bool) int {
	app := manager.New()
	result, err := app.Preflight(create)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s: auth: %v\n", label, err)
		return app.ExitCode(err)
	}
	if result.NeedsMount {
		fmt.Fprintf(os.Stderr, "%s: auth: mount the idev volume:\n", label)
		for _, command := range result.Commands {
			fmt.Fprintln(os.Stderr, "  "+command)
		}
		return 1
	}
	if result.Migrated {
		printAuthResult(result)
	}
	return 0
}

// authPostVerify is the post-setup and post-update auth gate.
func authPostVerify(label string) int {
	app := manager.New()
	if err := app.Verify(); err != nil {
		fmt.Fprintf(os.Stderr, "%s: auth: %v\n", label, err)
		return app.ExitCode(err)
	}
	return 0
}

func hasHelp(args []string) bool {
	for _, arg := range args {
		if arg == "-h" || arg == "--help" {
			return true
		}
	}
	return false
}

func hasDryRun(args []string) bool {
	for _, arg := range args {
		if arg == "--dry-run" {
			return true
		}
	}
	return false
}
