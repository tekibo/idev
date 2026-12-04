package cli

import (
	helptree "github.com/tekibo/idev/internal/cli/help"
	"github.com/tekibo/idev/internal/manager"
)

// Carthage runs the pinned Carthage on Linux.
func Carthage(args []string) int {
	return xcodeTool("carthage", args)
}

// XcodeGen runs the pinned XcodeGen on Linux.
func XcodeGen(args []string) int {
	return xcodeTool("xcodegen", args)
}

// Tuist runs Tuist's ProjectDescription project generation on Linux.
func Tuist(args []string) int {
	return xcodeTool("tuist", args)
}

func xcodeTool(name string, args []string) int {
	if wantsHelp(args) {
		return helptree.Show([]string{name}, JSON)
	}
	app := manager.New()
	command, err := app.XcodeToolCommand(name, args)
	return runUpstream(name, app, command, err)
}
