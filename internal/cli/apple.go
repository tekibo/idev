package cli

import (
	"context"
	"fmt"
	"os"

	helptree "github.com/tekibo/idev/internal/cli/help"
	"github.com/tekibo/idev/internal/manager"
)

// DeviceRun runs the apple-dev device-run script.
func DeviceRun(args []string) int {
	if wantsHelp(args) {
		return helptree.Show([]string{"device-run"}, JSON)
	}
	return runApple("device-run.sh", "device-run", args)
}

func wantsHelp(args []string) bool {
	return len(args) == 1 && (args[0] == "-h" || args[0] == "--help")
}

func runApple(script, label string, args []string) int {
	manager := manager.New()
	err := manager.RunApple(context.Background(), script, args, os.Stdin, os.Stdout, os.Stderr, JSON)
	if err != nil {
		fmt.Fprintf(os.Stderr, "idev %s: %v\n", label, err)
		return manager.ExitCode(err)
	}
	return 0
}
