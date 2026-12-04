package cli

import (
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
	command, err := app.XcodeBuildCommand(args)
	return runUpstream("xcodebuild", app, command, err)
}
