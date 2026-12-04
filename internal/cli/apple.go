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

// Ship runs the apple-dev ship script.
func Ship(args []string) int {
	script := []string{}
	env := map[string]string{}
	for index := 0; index < len(args); index++ {
		switch args[index] {
		case "-h", "--help":
			fmt.Println("Usage: idev ship [--upload] [--xcarchive [PATH]] | [--device [TEAMID]] | [--simulator] [--xcode-version V] [--xcode-build B]")
			return 0
		case "--xcode-version":
			index++
			if index >= len(args) {
				fmt.Fprintln(os.Stderr, "idev ship: --xcode-version needs a value")
				return 2
			}
			env["XCODE_VERSION"] = args[index]
		case "--xcode-build":
			index++
			if index >= len(args) {
				fmt.Fprintln(os.Stderr, "idev ship: --xcode-build needs a value")
				return 2
			}
			env["XCODE_BUILD"] = args[index]
		default:
			script = append(script, args[index])
		}
	}
	manager := manager.New()
	command, err := manager.ShipCommand(script, env)
	return runUpstream("ship", manager, command, err)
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
