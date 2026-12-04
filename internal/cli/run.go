// Package cli owns command parsing and text presentation.
package cli

import (
	"os"

	helptree "github.com/tekibo/idev/internal/cli/help"
)

// JSON emits machine-readable command events.
var JSON bool

// Private forces full private isolation for this run.
var Private bool

// Run dispatches the CLI.
func Run(args []string) int {
	for len(args) > 0 {
		if args[0] == "--json" {
			JSON = true
			args = args[1:]
			continue
		}
		if args[0] == "--private" {
			Private = true
			_ = os.Setenv("IDEV_PRIVATE", "1")
			args = args[1:]
			continue
		}
		break
	}
	if len(args) == 0 {
		return helptree.Show(nil, JSON)
	}
	if args[0] == "help" || args[0] == "-h" || args[0] == "--help" {
		return helptree.Show(args[1:], JSON)
	}
	if handled, code := helptree.PreDispatch(args, JSON); handled {
		return code
	}
	if code, stopped := rootGate(args); stopped {
		return code
	}
	return dispatch(args)
}
