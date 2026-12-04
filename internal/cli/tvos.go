package cli

import (
	"fmt"
	"os"

	helptree "github.com/tekibo/idev/internal/cli/help"
)

// Tvos runs the Apple TV tunnel commands.
func Tvos(args []string) int {
	if len(args) == 0 {
		return helptree.Show([]string{"tvos"}, JSON)
	}
	command := args[0]
	if command == "-h" || command == "--help" {
		return helptree.Show([]string{"tvos"}, JSON)
	}
	if wantsHelp(args[1:]) {
		return helptree.Show([]string{"tvos", command}, JSON)
	}
	switch command {
	case "pair":
		return tvosPair(args[1:])
	case "install":
		return tvosInstall(args[1:])
	case "launch":
		return tvosLaunch(args[1:])
	case "status":
		return tvosStatus(args[1:])
	default:
		fmt.Fprintf(os.Stderr, "idev tvos: unknown command %q\n", command)
		return 2
	}
}
