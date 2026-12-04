package cli

import (
	"fmt"
	"os"

	helptree "github.com/tekibo/idev/internal/cli/help"
	"github.com/tekibo/idev/internal/manager"
)

// XcodeBuild runs the generic xcode-arm xcodebuild. It refuses RN and Expo
// projects and points them at their own arm.
func XcodeBuild(args []string) int {
	if wantsHelp(args) {
		return helptree.Show([]string{"xcodebuild"}, JSON)
	}
	app := manager.New()
	if kind, owned := app.XcodeNodeOwned(args); owned {
		fmt.Fprintf(os.Stderr, "idev xcodebuild: %s belongs to the RN arm; use idev rn or idev expo\n", kind)
		return 2
	}
	command, err := app.XcodeBuildCommand(args)
	return runUpstream("xcodebuild", app, command, err)
}

// Xcbuild runs the xcode arm's xcbuild.py.
func Xcbuild(args []string) int {
	if wantsHelp(args) {
		return helptree.Show([]string{"xcbuild"}, JSON)
	}
	app := manager.New()
	if kind, owned := app.XcodeNodeOwned(args); owned {
		fmt.Fprintf(os.Stderr, "idev xcbuild: %s belongs to the RN arm; use idev rn or idev expo\n", kind)
		return 2
	}
	command, err := app.XcbuildCommand(args)
	return runUpstream("xcbuild", app, command, err)
}
